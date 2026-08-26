package config

import (
	"errors"
	"time"
)

func (c Config) Validate() error {
	if c.Addr == "" {
		return errors.New("addr must not be empty")
	}
	if c.DataDir == "" {
		return errors.New("data dir must not be empty")
	}
	if c.WebDir == "" {
		return errors.New("web dir must not be empty")
	}
	if c.SampleSeconds < 1 {
		return errors.New("sample seconds must be positive")
	}
	return nil
}

func (c Config) Interval() time.Duration {
	return time.Duration(c.SampleSeconds) * time.Second
}
