package audit

import (
	"encoding/json"
	"strconv"
	"time"

	"crushplant/internal/event"
	"crushplant/internal/store"
)

type Record struct {
	ID     string    `json:"id"`
	Seq    int64     `json:"seq"`
	Module string    `json:"module"`
	Kind   string    `json:"kind"`
	Detail string    `json:"detail"`
	At     time.Time `json:"at"`
}

type Recorder struct {
	store  *store.Store
	events <-chan event.Event
	stop   chan struct{}
	done   chan struct{}
}

func NewRecorder(st *store.Store, bus *event.Bus) (*Recorder, error) {
	r := &Recorder{
		store: st,
		stop:  make(chan struct{}),
		done:  make(chan struct{}),
	}
	events, cancel := bus.Subscribe(512)
	r.events = events
	go r.loop(cancel)
	return r, nil
}

func (r *Recorder) loop(cancel func()) {
	defer close(r.done)
	defer cancel()
	for {
		select {
		case <-r.stop:
			return
		case ev := <-r.events:
			r.write(ev)
		}
	}
}

func (r *Recorder) write(ev event.Event) error {
	seq, err := r.store.NextSeq(store.KeyAuditNextSeq)
	if err != nil {
		return err
	}
	rec := Record{
		ID:     ev.ID,
		Seq:    seq,
		Module: ev.Module,
		Kind:   ev.Kind,
		Detail: ev.Detail,
		At:     ev.At,
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	return r.store.Put(store.KeyAuditPrefix+strconv.FormatInt(seq, 10), string(raw))
}

func (r *Recorder) Close() {
	close(r.stop)
	<-r.done
}
