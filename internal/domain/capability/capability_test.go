package capability

import "testing"

func TestNewRejectsMissingIdentity(t *testing.T) {
	_, err := New(Input{Name: "", Version: "1.0.0", SourceID: "provider-a"})
	if err == nil { t.Fatal("expected missing name to be rejected") }
}

func TestNewTrimsAndNormalizesCapabilityMetadata(t *testing.T) {
	got, err := New(Input{Name: "  files.read  ", Version: "1.0.0", SourceID: " provider-a ", Description: " Read a file "})
	if err != nil { t.Fatalf("New() error = %v", err) }
	if got.Name() != "files.read" || got.SourceID() != "provider-a" { t.Fatalf("unexpected normalized capability: %#v", got) }
}

func TestRegistryRejectsDuplicateCapabilityVersion(t *testing.T) {
	first, _ := New(Input{Name: "files.read", Version: "1.0.0", SourceID: "provider-a"})
	second, _ := New(Input{Name: "files.read", Version: "1.0.0", SourceID: "provider-b"})
	r := NewRegistry()
	if err := r.Register(first); err != nil { t.Fatal(err) }
	if err := r.Register(second); err == nil { t.Fatal("expected duplicate version registration to fail") }
}

func TestRegistryAllowsDifferentVersions(t *testing.T) {
	r := NewRegistry()
	for _, version := range []string{"1.0.0", "2.0.0"} {
		item, err := New(Input{Name: "files.read", Version: version, SourceID: "provider-a"})
		if err != nil { t.Fatal(err) }
		if err := r.Register(item); err != nil { t.Fatalf("register %s: %v", version, err) }
	}
	if got := len(r.List()); got != 2 { t.Fatalf("List() returned %d items, want 2", got) }
}
