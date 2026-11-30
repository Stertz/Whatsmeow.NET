package main

import (
	"encoding/csv"
	"os"
	"reflect"
	"testing"

	"go.mau.fi/whatsmeow"
)

func TestUpstreamMethodInventoryMatchesPinnedClient(t *testing.T) {
	inventory, err := os.Open("../docs/upstream-methods.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer inventory.Close()

	reader := csv.NewReader(inventory)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 3
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	client := reflect.TypeFor[*whatsmeow.Client]()
	if len(rows) != 1+client.NumMethod() {
		t.Fatalf("inventory includes %d methods, upstream exposes %d", len(rows)-1, client.NumMethod())
	}
	for i, row := range rows[1:] {
		upstream, status, dotnet := row[0], row[1], row[2]
		if method := client.Method(i).Name; upstream != method {
			t.Errorf("inventory entry %d: expected %s, got %s", i+1, method, upstream)
		}
		switch status {
		case "complete", "partial":
			if dotnet == "-" || dotnet == "" {
				t.Errorf("%s has no documented .NET API", upstream)
			}
		case "pending", "excluded":
			if dotnet != "-" {
				t.Errorf("%s is pending but has a documented .NET API", upstream)
			}
		default:
			t.Errorf("%s has invalid status %q", upstream, status)
		}
	}
}
