package sim

import (
	"math"
	"sync"
)

type Devices struct {
	Current     float64 `json:"current"`
	Hopper      float64 `json:"hopper"`
	Tonnage     float64 `json:"tonnage"`
	ChuteLevel  float64 `json:"chute_level"`
	MagnetAlarm bool    `json:"magnet_alarm"`
	BeltPos     float64 `json:"belt_pos"`
}

type Simulator struct {
	mu      sync.Mutex
	devices Devices
	step    int64
	seed    float64
}

func NewSimulator(seed float64) *Simulator {
	return &Simulator{seed: seed}
}

func (s *Simulator) Set(d Devices) {
	s.mu.Lock()
	s.devices = d
	s.mu.Unlock()
}

func (s *Simulator) Snapshot() Devices {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.devices
}

func (s *Simulator) Step() Devices {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.step++
	s.devices.Current = s.nextCurrent()
	s.devices.Hopper = s.nextHopper()
	s.devices.Tonnage = s.nextTonnage()
	s.devices.ChuteLevel = s.nextChuteLevel()
	s.devices.BeltPos = s.nextBeltPos()
	return s.devices
}

func (s *Simulator) nextCurrent() float64 {
	wave := math.Sin(float64(s.step)/7.0) * 4.0
	return 120 + wave + s.seed
}

func (s *Simulator) nextHopper() float64 {
	wave := math.Sin(float64(s.step)/7.0) * 0.2
	return math.Max(0, math.Min(100, s.devices.Hopper+wave))
}

func (s *Simulator) nextTonnage() float64 {
	wave := math.Sin(float64(s.step)/7.0) * 4.0
	return 80 + wave
}

func (s *Simulator) nextChuteLevel() float64 {
	wave := math.Sin(float64(s.step)/9.0) * 0.3
	return math.Max(0, math.Min(200, s.devices.ChuteLevel+wave))
}

func (s *Simulator) nextBeltPos() float64 {
	return math.Mod(s.devices.BeltPos+3, 40)
}
