package ui

import (
	"path/filepath"
	"testing"
)

func TestLoadFileCommandReadsParquet(t *testing.T) {
	filename := filepath.Join("..", "userdata.parquet")

	cmd := Model{}.loadFile(filename)
	msg := cmd()

	switch m := msg.(type) {
	case fileLoadedMsg:
		if len(m.rows) == 0 {
			t.Fatalf("expected rows from %s, got 0", filename)
		}
		if len(m.headers) == 0 {
			t.Fatalf("expected headers from %s, got 0", filename)
		}
	case errMsg:
		t.Fatalf("loadFile returned error for %s: %v", filename, m.err)
	default:
		t.Fatalf("unexpected message type %T from loadFile", msg)
	}
}

func TestFileLoadedMessageAppliesBeforeResize(t *testing.T) {
	filename := filepath.Join("..", "userdata.parquet")

	cmd := Model{}.loadFile(filename)
	msg := cmd()

	m := NewModel("", nil, nil)
	updated, _ := m.Update(msg)

	loaded, ok := updated.(Model)
	if !ok {
		t.Fatalf("unexpected model type %T", updated)
	}

	if loaded.State != ViewTable {
		t.Fatalf("expected state to be ViewTable after loading, got %v", loaded.State)
	}
	if loaded.Filename != filename {
		t.Fatalf("filename not applied, got %q", loaded.Filename)
	}
	if loaded.Table.Width() <= 0 {
		t.Fatalf("table width not initialized after loading, got %d", loaded.Table.Width())
	}

	// Ensure rendering doesn't panic even if no resize message arrived yet.
	_ = loaded.View()
}
