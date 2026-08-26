package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"crushplant/internal/audit"
	"crushplant/internal/belt"
	"crushplant/internal/chute"
	"crushplant/internal/cone"
	"crushplant/internal/config"
	"crushplant/internal/console"
	"crushplant/internal/control"
	"crushplant/internal/event"
	"crushplant/internal/feeder"
	"crushplant/internal/jaw"
	"crushplant/internal/level"
	"crushplant/internal/magnet"
	"crushplant/internal/screen"
	"crushplant/internal/sim"
	"crushplant/internal/store"
)

func main() {
	cfg := config.Default()
	flag.StringVar(&cfg.Addr, "addr", cfg.Addr, "listen address")
	flag.StringVar(&cfg.DataDir, "data", cfg.DataDir, "data directory")
	flag.StringVar(&cfg.WebDir, "web", cfg.WebDir, "web directory")
	flag.IntVar(&cfg.SampleSeconds, "sample", cfg.SampleSeconds, "sample interval seconds")
	flag.Float64Var(&cfg.Seed, "seed", cfg.Seed, "simulator seed")
	flag.Parse()
	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}
	st, err := store.New(cfg.StorePath())
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("state file: %s", st.Path())
	bus := event.NewBus()
	rec, err := audit.NewRecorder(st, bus)
	if err != nil {
		log.Fatal(err)
	}
	defer rec.Close()
	coneDevice, err := cone.NewCone(st, 200)
	if err != nil {
		log.Fatal(err)
	}
	levelDevice, err := level.NewLevel(st)
	if err != nil {
		log.Fatal(err)
	}
	feederDevice, err := feeder.NewFeeder(st)
	if err != nil {
		log.Fatal(err)
	}
	jawDevice, err := jaw.NewJaw(st, 150)
	if err != nil {
		log.Fatal(err)
	}
	beltDevice, err := belt.NewBelt(st)
	if err != nil {
		log.Fatal(err)
	}
	magnetDevice, err := magnet.NewMagnet(st)
	if err != nil {
		log.Fatal(err)
	}
	screenDevice, err := screen.NewScreen(st)
	if err != nil {
		log.Fatal(err)
	}
	chuteDevice, err := chute.NewChute(st)
	if err != nil {
		log.Fatal(err)
	}
	line := control.NewLine(st, bus, feederDevice, jawDevice, beltDevice, magnetDevice, screenDevice, chuteDevice, coneDevice, levelDevice)
	line.Wire()
	simDevice := sim.NewSimulator(cfg.Seed)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go sim.ScanLoop(ctx, simDevice, coneDevice, levelDevice, chuteDevice, magnetDevice, beltDevice, cfg.Interval())
	srv := console.NewServer(st, bus, rec, line, simDevice, cfg.WebDir)
	server := &http.Server{Addr: cfg.Addr, Handler: srv.Router()}
	go func() {
		log.Printf("crushplant listening on %s", cfg.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = server.Shutdown(shutdownCtx)
	cancel()
}
