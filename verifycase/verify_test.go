package verifycase

import (
	"testing"

	"crushplant/internal/belt"
	"crushplant/internal/level"
	"crushplant/internal/store"
)

func TestCrsBeltScaleMapFresh(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	b, err := belt.NewBelt(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.BuildMap([]float64{10, 10, 10}); err != nil {
		t.Fatal(err)
	}
	if err := b.Extend(10); err != nil {
		t.Fatal(err)
	}
	label, ok := b.SegmentAt(35)
	if !ok {
		t.Fatalf("extended belt must expose the new segment")
	}
	if label != "S4" {
		t.Fatalf("position 35 must map to the new segment, got %s", label)
	}
	l, err := level.NewLevel(st)
	if err != nil {
		t.Fatal(err)
	}
	l.SetTonnage(80)
	if _, _, err := l.ScaleRead(b, 5); err != nil {
		t.Fatal(err)
	}
	if err := b.BuildMap([]float64{20, 20}); err != nil {
		t.Fatal(err)
	}
	readLabel, tonnage, err := l.ScaleRead(b, 25)
	if err != nil {
		t.Fatal(err)
	}
	if readLabel != "S2" || tonnage != 80 {
		t.Fatalf("scale read must use the refreshed map, got %s/%v", readLabel, tonnage)
	}
}
