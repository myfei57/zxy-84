package config

import "path/filepath"

type Config struct {
	Addr          string
	DataDir       string
	WebDir        string
	SampleSeconds int
	Seed          float64
}

func Default() Config {
	return Config{
		Addr:          ":8080",
		DataDir:       "./data",
		WebDir:        "web",
		SampleSeconds: 2,
		Seed:          1,
	}
}

func (c Config) StorePath() string {
	return filepath.Join(c.DataDir, "state.json")
}
