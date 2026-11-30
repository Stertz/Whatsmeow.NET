package main

import (
	"bytes"
	"encoding/csv"
	"flag"
	"fmt"
	"go/ast"
	"go/build"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// exitChanged reports that the compared version differs from the pin.
const exitChanged = 3

type method struct {
	signature   string
	deprecation string
}

type binding struct {
	status string
	api    string
}

type comparison struct {
	added, removed, deprecated, changed, allDeprecated []string
}

func (c comparison) hasChanges() bool {
	return len(c.added)+len(c.removed)+len(c.deprecated)+len(c.changed) != 0
}

func main() {
	pinnedDir := flag.String("pinned-dir", "", "Path to the pinned Whatsmeow module")
	targetDir := flag.String("target-dir", "", "Path to the Whatsmeow module to compare")
	pinnedVersion := flag.String("pinned-version", "", "Pinned module version")
	targetVersion := flag.String("target-version", "", "Compared module version")
	inventoryPath := flag.String("inventory", "", "Optional path to docs/upstream-methods.tsv")
	failOnChange := flag.Bool("fail-on-change", false, fmt.Sprintf("Exit with code %d when the API changed", exitChanged))
	flag.Parse()

	changed, err := run(*pinnedDir, *targetDir, *pinnedVersion, *targetVersion, *inventoryPath)
	switch {
	case err != nil:
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	case changed && *failOnChange:
		os.Exit(exitChanged)
	}
}

func run(pinnedDir, targetDir, pinnedVersion, targetVersion, inventoryPath string) (bool, error) {
	pinned, err := scanMethods(pinnedDir)
	if err != nil {
		return false, err
	}
	target, err := scanMethods(targetDir)
	if err != nil {
		return false, err
	}
	inventory, err := readInventory(inventoryPath)
	if err != nil {
		return false, err
	}
	fmt.Print(renderReport(pinnedVersion, targetVersion, pinned, target, inventory))
	return compare(pinned, target).hasChanges(), nil
}

func scanMethods(dir string) (map[string]method, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	result := make(map[string]method)
	fileSet := token.NewFileSet()
	for _, entry := range files {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		matches, err := build.Default.MatchFile(dir, name)
		if err != nil {
			return nil, err
		}
		if !matches {
			continue
		}
		file, err := parser.ParseFile(fileSet, filepath.Join(dir, name), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		if file.Name.Name != "whatsmeow" {
			continue
		}
		for _, declaration := range file.Decls {
			fn, ok := declaration.(*ast.FuncDecl)
			if !ok || !fn.Name.IsExported() || !isClientMethod(fn) {
				continue
			}
			var signature bytes.Buffer
			if err := format.Node(&signature, fileSet, fn.Type); err != nil {
				return nil, err
			}
			result[fn.Name.Name] = method{signature.String(), deprecation(fn.Doc)}
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("no exported Whatsmeow Client methods found in %s", dir)
	}
	return result, nil
}

func isClientMethod(fn *ast.FuncDecl) bool {
	if fn.Recv == nil || len(fn.Recv.List) != 1 {
		return false
	}
	receiver := fn.Recv.List[0].Type
	if pointer, ok := receiver.(*ast.StarExpr); ok {
		receiver = pointer.X
	}
	name, ok := receiver.(*ast.Ident)
	return ok && name.Name == "Client"
}

func deprecation(doc *ast.CommentGroup) string {
	for _, paragraph := range strings.Split(doc.Text(), "\n\n") {
		if message, ok := strings.CutPrefix(paragraph, "Deprecated:"); ok {
			return strings.Join(strings.Fields(message), " ")
		}
	}
	return ""
}

func readInventory(path string) (map[string]binding, error) {
	if path == "" {
		return nil, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 3
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("could not read the method inventory: %w", err)
	}
	result := make(map[string]binding, len(rows))
	for _, row := range rows[min(1, len(rows)):] {
		result[row[0]] = binding{row[1], row[2]}
	}
	return result, nil
}

func compare(pinned, target map[string]method) comparison {
	var result comparison
	for name, before := range pinned {
		after, ok := target[name]
		if !ok {
			result.removed = append(result.removed, name)
			continue
		}
		if before.signature != after.signature {
			result.changed = append(result.changed, name)
		}
		if before.deprecation == "" && after.deprecation != "" {
			result.deprecated = append(result.deprecated, name)
		}
	}
	for name, item := range target {
		if _, ok := pinned[name]; !ok {
			result.added = append(result.added, name)
			if item.deprecation != "" {
				result.deprecated = append(result.deprecated, name)
			}
		}
		if item.deprecation != "" {
			result.allDeprecated = append(result.allDeprecated, name)
		}
	}
	for _, names := range [][]string{result.added, result.removed, result.deprecated, result.changed, result.allDeprecated} {
		slices.Sort(names)
	}
	return result
}

func renderReport(pinnedVersion, targetVersion string, pinned, target map[string]method, inventory map[string]binding) string {
	result := compare(pinned, target)
	var report strings.Builder
	fmt.Fprintln(&report, "# Whatsmeow Client API comparison")
	fmt.Fprintf(&report, "\n- Pinned: `%s` (%d methods)\n- Compared: `%s` (%d methods)\n",
		pinnedVersion, len(pinned), targetVersion, len(target))
	if result.hasChanges() {
		fmt.Fprintln(&report, "- Result: **the API changed.** Update the pin, the inventory, and the affected .NET bindings.")
	} else {
		fmt.Fprintln(&report, "- Result: no API changes.")
	}

	describe := func(name string) string {
		if inventory == nil {
			return ""
		}
		entry, ok := inventory[name]
		switch {
		case !ok:
			return " (not in the inventory)"
		case entry.api == "-":
			return " (" + entry.status + ")"
		default:
			return fmt.Sprintf(" (%s: %s)", entry.status, entry.api)
		}
	}
	list := func(title string, names []string, notes bool) {
		fmt.Fprintf(&report, "\n## %s (%d)\n\n", title, len(names))
		if len(names) == 0 {
			fmt.Fprintln(&report, "None.")
			return
		}
		for _, name := range names {
			fmt.Fprintf(&report, "- `%s`%s", name, describe(name))
			if notes {
				fmt.Fprintf(&report, " — %s", target[name].deprecation)
			}
			fmt.Fprintln(&report)
		}
	}
	list("New methods", result.added, false)
	list("Removed methods", result.removed, false)
	list("Newly deprecated methods", result.deprecated, true)
	list("Changed signatures", result.changed, false)
	list("All deprecated methods in the compared version", result.allDeprecated, true)
	return report.String()
}
