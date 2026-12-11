package galefile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDatabaseAndCodeID(t *testing.T) {
	dir := t.TempDir()
	if HasDatabase(dir) {
		t.Fatal("empty folder has a database")
	}
	if err := os.WriteFile(Database(dir), nil, 0o600); err != nil || !HasDatabase(dir) || filepath.Base(Database(dir)) != "data.sqlite3" {
		t.Fatalf("database not found: %v", err)
	}
	for in, want := range map[string]string{"e5rg8f": "E5RG8F", "gale://profile/sync/clone/abc123/": "ABC123"} {
		if id, ok := CodeID(in); !ok || id != want {
			t.Errorf("CodeID(%q) = %q, %v", in, id, ok)
		}
	}
	if _, ok := CodeID("nope"); ok {
		t.Error("accepted junk")
	}
}
