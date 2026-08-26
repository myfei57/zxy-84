package audit

import (
	"encoding/json"

	"crushplant/internal/store"
)

func (r *Recorder) List(module string) ([]Record, error) {
	return r.Query(0, module, "")
}

func (r *Recorder) Query(after int64, module, kind string) ([]Record, error) {
	keys := r.store.Keys()
	out := make([]Record, 0)
	for _, key := range keys {
		if len(key) <= len(store.KeyAuditPrefix) || key[:len(store.KeyAuditPrefix)] != store.KeyAuditPrefix {
			continue
		}
		raw, ok := r.store.Get(key)
		if !ok {
			continue
		}
		var rec Record
		if err := json.Unmarshal([]byte(raw), &rec); err != nil {
			return nil, err
		}
		if rec.Seq <= after {
			continue
		}
		if module != "" && rec.Module != module {
			continue
		}
		if kind != "" && rec.Kind != kind {
			continue
		}
		out = append(out, rec)
	}
	return out, nil
}

func (r *Recorder) Latest() (Record, bool, error) {
	keys := r.store.Keys()
	latest := Record{}
	found := false
	for _, key := range keys {
		if len(key) <= len(store.KeyAuditPrefix) || key[:len(store.KeyAuditPrefix)] != store.KeyAuditPrefix {
			continue
		}
		raw, ok := r.store.Get(key)
		if !ok {
			continue
		}
		var rec Record
		if err := json.Unmarshal([]byte(raw), &rec); err != nil {
			return Record{}, false, err
		}
		if !found || rec.Seq > latest.Seq {
			latest = rec
			found = true
		}
	}
	return latest, found, nil
}
