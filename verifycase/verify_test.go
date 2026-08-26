package verifycase

import (
	"path/filepath"
	"testing"

	"crushplant/internal/cone"
	"crushplant/internal/jaw"
	"crushplant/internal/store"
)

func TestCrsCurrentBaselineFresh(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	c, err := cone.NewCone(st, 200)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Recalibrate(100); err != nil {
		t.Fatal(err)
	}
	j, err := jaw.NewJaw(st, 150)
	if err != nil {
		t.Fatal(err)
	}
	j.SyncGain(c.Gain())
	if err := c.Recalibrate(200); err != nil {
		t.Fatal(err)
	}
	if !j.Stall(c, 160) {
		t.Fatalf("stall judge must use the fresh gain")
	}
	path := filepath.Join(t.TempDir(), "state.json")
	fs, err := store.New(path)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := cone.NewCone(fs, 200)
	if err != nil {
		t.Fatal(err)
	}
	if err := c2.Recalibrate(100); err != nil {
		t.Fatal(err)
	}
	restarted, err := cone.NewCone(fs, 200)
	if err != nil {
		t.Fatal(err)
	}
	if restarted.Gain() != 2 {
		t.Fatalf("cone gain must survive restart")
	}
}
