package belt

import (
	"encoding/json"
	"fmt"

	"crushplant/internal/store"
)

type ScaleSegment struct {
	Index int     `json:"index"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Label string  `json:"label"`
}

func (b *Belt) BuildMap(lengths []float64) error {
	b.mu.Lock()
	segments := make([]ScaleSegment, 0, len(lengths))
	cursor := 0.0
	for i, length := range lengths {
		segments = append(segments, ScaleSegment{
			Index: i,
			Start: cursor,
			End:   cursor + length,
			Label: fmt.Sprintf("S%d", i+1),
		})
		cursor += length
	}
	b.segments = segments
	b.length = cursor
	b.mu.Unlock()
	return b.persistMap()
}

func (b *Belt) Extend(extra float64) error {
	b.mu.Lock()
	lengths := make([]float64, 0, len(b.segments)+1)
	for _, seg := range b.segments {
		lengths = append(lengths, seg.End-seg.Start)
	}
	lengths = append(lengths, extra)
	b.mu.Unlock()
	return b.BuildMap(lengths)
}

func (b *Belt) SegmentAt(pos float64) (string, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, seg := range b.segments {
		if pos >= seg.Start && pos < seg.End {
			return seg.Label, true
		}
	}
	return "", false
}

func (b *Belt) persistMap() error {
	b.mu.Lock()
	raw, err := json.Marshal(b.segments)
	b.mu.Unlock()
	if err != nil {
		return err
	}
	return b.store.Put(store.KeyBeltScaleMap, string(raw))
}

func (b *Belt) loadMap() error {
	raw, ok := b.store.Get(store.KeyBeltScaleMap)
	if !ok || raw == "" {
		return nil
	}
	var segments []ScaleSegment
	if err := json.Unmarshal([]byte(raw), &segments); err != nil {
		return err
	}
	b.mu.Lock()
	b.segments = segments
	if len(segments) > 0 {
		b.length = segments[len(segments)-1].End
	}
	b.mu.Unlock()
	return nil
}
