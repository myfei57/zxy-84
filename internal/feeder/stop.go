package feeder

import "crushplant/internal/store"

func (f *Feeder) Stop() error {
	f.mu.Lock()
	f.running = false
	f.stopped = true
	f.mu.Unlock()
	return f.store.Put(store.KeyFeederStopped, store.BoolString(true))
}
