package verifycase

import (
	"path/filepath"
	"testing"

	"crushplant/internal/belt"
	"crushplant/internal/cone"
	"crushplant/internal/store"
)

func TestCrsStopOrder(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	b, err := belt.NewBelt(st)
	if err != nil {
		t.Fatal(err)
	}
	c, err := cone.NewCone(st, 200)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Stop(b); err == nil {
		t.Fatalf("cone stop must reject while the discharge belt is not drained")
	}
	path := filepath.Join(t.TempDir(), "state.json")
	fs, err := store.New(path)
	if err != nil {
		t.Fatal(err)
	}
	b2, err := belt.NewBelt(fs)
	if err != nil {
		t.Fatal(err)
	}
	if err := b2.SetDrained(true); err != nil {
		t.Fatal(err)
	}
	if raw, ok := fs.Get(store.KeyBeltDrained); !ok || raw != "true" {
		t.Fatalf("belt drain must persist")
	}
	restarted, err := belt.NewBelt(fs)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := cone.NewCone(fs, 200)
	if err != nil {
		t.Fatal(err)
	}
	if err := c2.Stop(restarted); err != nil {
		t.Fatalf("cone stop must accept a drained belt after restart")
	}
}
