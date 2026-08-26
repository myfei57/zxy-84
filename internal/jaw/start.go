package jaw

import "errors"

var ErrJawAlreadyRunning = errors.New("jaw already running")

func (j *Jaw) Start() error {
	j.mu.Lock()
	if j.state == StateRunning {
		j.mu.Unlock()
		return ErrJawAlreadyRunning
	}
	j.state = StateRunning
	j.mu.Unlock()
	return nil
}
