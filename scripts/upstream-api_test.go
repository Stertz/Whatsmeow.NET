package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const pinnedFixture = `package whatsmeow
type Client struct{}
func (*Client) Removed() {}
func (*Client) DeprecatedLater() {}
func (*Client) Changed() string { return "" }
func (*Client) hidden() {}
`

func TestCompareFindsAddedRemovedDeprecatedAndChangedMethods(t *testing.T) {
	pinned := scanFixture(t, pinnedFixture)
	target := scanFixture(t, `package whatsmeow
type Client struct{}
type Other struct{}
func (Client) Added() {}
// DeprecatedLater is old.
//
// Deprecated: Use Added instead.
func (c *Client) DeprecatedLater() {}
func (*Client) Changed() int { return 0 }
func (*Other) Excluded() {}
`)
	inventory := map[string]binding{
		"Removed":         {"complete", "RemovedAsync"},
		"DeprecatedLater": {"pending", "-"},
	}

	report := renderReport("pinned", "next", pinned, target, inventory)

	for _, expected := range []string{
		"- Result: **the API changed.**",
		"## New methods (1)\n\n- `Added` (not in the inventory)",
		"## Removed methods (1)\n\n- `Removed` (complete: RemovedAsync)",
		"## Newly deprecated methods (1)\n\n- `DeprecatedLater` (pending) — Use Added instead.",
		"## Changed signatures (1)\n\n- `Changed` (not in the inventory)",
	} {
		if !strings.Contains(report, expected) {
			t.Fatalf("report omitted %q:\n%s", expected, report)
		}
	}
	if !compare(pinned, target).hasChanges() {
		t.Fatal("expected the comparison to report changes")
	}
}

func TestCompareIdenticalVersionsReportsNoChanges(t *testing.T) {
	pinned := scanFixture(t, pinnedFixture)

	report := renderReport("pinned", "pinned", pinned, pinned, nil)

	if compare(pinned, pinned).hasChanges() || !strings.Contains(report, "- Result: no API changes.") ||
		!strings.Contains(report, "## New methods (0)\n\nNone.") || strings.Contains(report, "(not in the inventory)") {
		t.Fatalf("unexpected report for identical versions:\n%s", report)
	}
}

func TestReadInventoryMapsStatusesAndRejectsMalformedRows(t *testing.T) {
	dir := t.TempDir()
	valid := filepath.Join(dir, "valid.tsv")
	writeFile(t, valid, "Upstream method\tStatus\t.NET API\nConnect\tcomplete\tConnectDeviceAsync\n")
	inventory, err := readInventory(valid)
	if err != nil || inventory["Connect"] != (binding{"complete", "ConnectDeviceAsync"}) || len(inventory) != 1 {
		t.Fatalf("unexpected inventory: %v (%v)", inventory, err)
	}
	if inventory, err := readInventory(""); err != nil || inventory != nil {
		t.Fatalf("an omitted inventory must be empty, got %v (%v)", inventory, err)
	}
	malformed := filepath.Join(dir, "malformed.tsv")
	writeFile(t, malformed, "Upstream method\tStatus\t.NET API\nConnect\tcomplete\n")
	if _, err := readInventory(malformed); err == nil {
		t.Fatal("expected a malformed inventory to be rejected")
	}
	if _, err := readInventory(filepath.Join(dir, "missing.tsv")); err == nil {
		t.Fatal("expected a missing inventory to be rejected")
	}
}

func TestRunReportsChangesAndScanFailures(t *testing.T) {
	pinned := fixtureDir(t, pinnedFixture)
	target := fixtureDir(t, pinnedFixture+"func (*Client) Added() {}\n")
	if changed, err := run(pinned, pinned, "a", "a", ""); err != nil || changed {
		t.Fatalf("expected identical modules to match, got %v (%v)", changed, err)
	}
	if changed, err := run(pinned, target, "a", "b", ""); err != nil || !changed {
		t.Fatalf("expected an added method to be reported, got %v (%v)", changed, err)
	}
	empty := t.TempDir()
	for _, dirs := range [][2]string{{empty, target}, {pinned, empty}} {
		if _, err := run(dirs[0], dirs[1], "a", "b", ""); err == nil {
			t.Fatal("expected a module without Client methods to fail")
		}
	}
	if _, err := run(pinned, target, "a", "b", filepath.Join(empty, "missing.tsv")); err == nil {
		t.Fatal("expected a missing inventory to fail")
	}
}

func scanFixture(t *testing.T, code string) map[string]method {
	t.Helper()
	result, err := scanMethods(fixtureDir(t, code))
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 3 {
		t.Fatalf("expected three exported Client methods, got %v", result)
	}
	return result
}

func fixtureDir(t *testing.T, code string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "client.go"), code)
	writeFile(t, filepath.Join(dir, "ignored.go"), "//go:build ignore\n\npackage whatsmeow\nfunc (*Client) Ignored() {}")
	return dir
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}
