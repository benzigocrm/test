package exchange

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"bakery_bot/internal/config"
)

func newExchange(t *testing.T) (*Exchange, config.Folders) {
	t.Helper()

	dir := t.TempDir()
	folders := config.Folders{
		Inbound:    filepath.Join(dir, "inbound"),
		Archive:    filepath.Join(dir, "archive"),
		Quarantine: filepath.Join(dir, "quarantine"),
		Outbound:   filepath.Join(dir, "outbound"),
	}
	e, err := New(folders)
	if err != nil {
		t.Fatal(err)
	}

	return e, folders
}

func put(t *testing.T, dir, name string) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(dir, name), []byte("<x/>"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestList_SkipsForeignAndUnfinishedFiles(t *testing.T) {
	e, folders := newExchange(t)
	put(t, folders.Inbound, "IN_2_20261125.xml")
	put(t, folders.Inbound, "IN_1_20261125.xml")
	put(t, folders.Inbound, "IN_3_20261125.xml.part")
	put(t, folders.Inbound, "notes.txt")

	names, err := e.List()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"IN_1_20261125.xml", "IN_2_20261125.xml"}; !slices.Equal(names, want) {
		t.Fatalf("got %v, want %v", names, want)
	}
}

func TestArchive_MovesTheFile(t *testing.T) {
	e, folders := newExchange(t)
	put(t, folders.Inbound, "IN_1_20261125.xml")

	if err := e.Archive("IN_1_20261125.xml"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(folders.Archive, "IN_1_20261125.xml")); err != nil {
		t.Fatal(err)
	}
	if names, _ := e.List(); len(names) != 0 {
		t.Fatalf("inbound is not empty: %v", names)
	}
}

func TestWriteResult_LeavesOnlyTheFinalFile(t *testing.T) {
	e, folders := newExchange(t)

	if err := e.WriteResult("IN_1_20261125.xml", []byte("<ok/>")); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(folders.Outbound)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "OUT_1_20261125.xml" {
		t.Fatalf("unexpected outbound: %v", entries)
	}
}
