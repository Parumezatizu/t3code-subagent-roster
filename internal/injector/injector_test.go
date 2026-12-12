package injector

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncRemove(t *testing.T) {
	h := t.TempDir()
	dir := filepath.Join(h, "runtime/versions/v/client")
	index := filepath.Join(dir, "index.html")
	original := `<body><script src="quota.js"></script></body>`
	if err := WriteAtomic(index, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	read := func(p string) string {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	if err := SyncStateOnly(h, []byte("{}")); err != nil || read(index) != original || read(filepath.Join(dir, StateFilename)) != "{}" {
		t.Fatal(err)
	}
	for range 2 {
		if n, e := SyncAll(h, []byte("script"), []byte("{}")); n != 1 || e != nil {
			t.Fatal(n, e)
		}
	}
	if strings.Count(read(index), ScriptMarker) != 1 {
		t.Fatal(read(index))
	}
	if n, e := RemoveAll(h); n != 1 || e != nil || read(index) != original {
		t.Fatal(n, e)
	}
}
