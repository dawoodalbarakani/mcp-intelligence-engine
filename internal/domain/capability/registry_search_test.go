package capability

import (
	"testing"
)

func TestRegistrySearchMatchesNameAndDescriptionCaseInsensitively(t *testing.T) {
	r := NewRegistry()
	items := []Input{
		{Name: "files.read", Version: "1.0.0", SourceID: "provider-a", Description: "Read a document"},
		{Name: "tasks.create", Version: "1.0.0", SourceID: "provider-a", Description: "Create a task"},
	}
	for _, input := range items {
		item, err := New(input)
		if err != nil { t.Fatal(err) }
		if err := r.Register(item); err != nil { t.Fatal(err) }
	}

	got := r.Search("DOCUMENT")
	if len(got) != 1 || got[0].Name() != "files.read" {
		t.Fatalf("Search() = %#v, want only files.read", got)
	}
}

func TestRegistrySearchEmptyQueryReturnsAllCapabilities(t *testing.T) {
	r := NewRegistry()
	for _, version := range []string{"1.0.0", "2.0.0"} {
		item, err := New(Input{Name: "files.read", Version: version, SourceID: "provider-a"})
		if err != nil { t.Fatal(err) }
		if err := r.Register(item); err != nil { t.Fatal(err) }
	}
	if got := len(r.Search("  ")); got != 2 {
		t.Fatalf("Search(empty) returned %d items, want 2", got)
	}
}

func TestRegistryInspectReturnsExactVersion(t *testing.T) {
	r := NewRegistry()
	for _, version := range []string{"1.0.0", "2.0.0"} {
		item, err := New(Input{Name: "files.read", Version: version, SourceID: "provider-a"})
		if err != nil { t.Fatal(err) }
		if err := r.Register(item); err != nil { t.Fatal(err) }
	}
	got, ok := r.Inspect("files.read", "2.0.0")
	if !ok || got.Version() != "2.0.0" {
		t.Fatalf("Inspect() = %#v, %v; want version 2.0.0", got, ok)
	}
	if _, ok := r.Inspect("files.read", "3.0.0"); ok {
		t.Fatal("Inspect() found an unregistered version")
	}
}
