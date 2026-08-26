package event

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID     string    `json:"id"`
	Module string    `json:"module"`
	Kind   string    `json:"kind"`
	Detail string    `json:"detail"`
	Seq    int64     `json:"seq"`
	At     time.Time `json:"at"`
}

type Bus struct {
	mu   sync.Mutex
	subs []chan Event
	seq  int64
}

func NewBus() *Bus {
	return &Bus{}
}

func (b *Bus) Publish(module, kind, detail string) Event {
	b.mu.Lock()
	b.seq++
	ev := Event{
		ID:     uuid.NewString(),
		Module: module,
		Kind:   kind,
		Detail: detail,
		Seq:    b.seq,
		At:     time.Now(),
	}
	subs := make([]chan Event, len(b.subs))
	copy(subs, b.subs)
	b.mu.Unlock()
	for _, ch := range subs {
		select {
		case ch <- ev:
		default:
		}
	}
	return ev
}

func (b *Bus) Subscribe(buffer int) (<-chan Event, func()) {
	ch := make(chan Event, buffer)
	b.mu.Lock()
	b.subs = append(b.subs, ch)
	b.mu.Unlock()
	cancel := func() {
		b.mu.Lock()
		for i, sub := range b.subs {
			if sub == ch {
				b.subs = append(b.subs[:i], b.subs[i+1:]...)
				break
			}
		}
		b.mu.Unlock()
		close(ch)
	}
	return ch, cancel
}
