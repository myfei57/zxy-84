package verifycase

import (
	"testing"

	"crushplant/internal/belt"
	"crushplant/internal/magnet"
	"crushplant/internal/store"
)

func TestCrsMagnetLatchRelease(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	m, err := magnet.NewMagnet(st)
	if err != nil {
		t.Fatal(err)
	}
	b, err := belt.NewBelt(st)
	if err != nil {
		t.Fatal(err)
	}
	m.SetBeltRelease(func() error {
		return b.Release(m)
	})
	if err := m.SetReady(true); err != nil {
		t.Fatal(err)
	}
	if err := m.SetAlarm(); err != nil {
		t.Fatal(err)
	}
	if err := b.SetInterlock(true); err != nil {
		t.Fatal(err)
	}
	if err := m.Clear(); err != nil {
		t.Fatal(err)
	}
	if err := b.Start(m); err != nil {
		t.Fatalf("belt must restart after the magnet clears")
	}
	if err := m.SetAlarm(); err != nil {
		t.Fatal(err)
	}
	if err := b.Release(m); err == nil {
		t.Fatalf("belt release must reject while the magnet is latched")
	}
}
