package store

import "encoding/json"

type Baseline struct {
	Kind  string  `json:"kind"`
	Value float64 `json:"value"`
	At    int64   `json:"at"`
}

func baselineKey(kind string) string {
	return "baseline." + kind
}

func (s *Store) SaveBaseline(kind string, value float64, at int64) error {
	raw, err := json.Marshal(Baseline{Kind: kind, Value: value, At: at})
	if err != nil {
		return err
	}
	return s.Put(baselineKey(kind), string(raw))
}

func (s *Store) LoadBaseline(kind string) (Baseline, bool, error) {
	raw, ok := s.Get(baselineKey(kind))
	if !ok || raw == "" {
		return Baseline{}, false, nil
	}
	var base Baseline
	if err := json.Unmarshal([]byte(raw), &base); err != nil {
		return Baseline{}, false, err
	}
	return base, true, nil
}
