package store

import "encoding/json"

type Snapshot struct {
	Values map[string]string `json:"values"`
}

func (s *Store) SnapshotAll() (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	values := make(map[string]string, len(s.data))
	for key, value := range s.data {
		values[key] = value
	}
	return Snapshot{Values: values}, nil
}

func (s *Store) RestoreSnapshot(snap Snapshot) error {
	s.mu.Lock()
	s.data = make(map[string]string, len(snap.Values))
	for key, value := range snap.Values {
		s.data[key] = value
	}
	err := s.flush()
	s.mu.Unlock()
	return err
}

func (s *Store) SaveSnapshot(key string) error {
	snap, err := s.SnapshotAll()
	if err != nil {
		return err
	}
	raw, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	return s.Put(key, string(raw))
}

func (s *Store) LoadSnapshot(key string) (Snapshot, bool, error) {
	raw, ok := s.Get(key)
	if !ok || raw == "" {
		return Snapshot{}, false, nil
	}
	var snap Snapshot
	if err := json.Unmarshal([]byte(raw), &snap); err != nil {
		return Snapshot{}, false, err
	}
	return snap, true, nil
}
