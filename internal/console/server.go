package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"crushplant/internal/audit"
	"crushplant/internal/control"
	"crushplant/internal/event"
	"crushplant/internal/sim"
	"crushplant/internal/store"
)

type Server struct {
	store  *store.Store
	bus    *event.Bus
	audit  *audit.Recorder
	line   *control.Line
	sim    *sim.Simulator
	webDir string
}

func NewServer(
	st *store.Store,
	bus *event.Bus,
	rec *audit.Recorder,
	line *control.Line,
	sim *sim.Simulator,
	webDir string,
) *Server {
	return &Server{
		store:  st,
		bus:    bus,
		audit:  rec,
		line:   line,
		sim:    sim,
		webDir: webDir,
	}
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", s.health)
	r.Get("/", s.index)
	r.Handle("/web/*", http.StripPrefix("/web", http.FileServer(http.Dir(s.webDir))))
	r.Route("/api", func(r chi.Router) {
		r.Get("/state", s.state)
		r.Get("/audit", s.auditList)
		r.Post("/feeder/start", s.feederStart)
		r.Post("/feeder/resume", s.feederResume)
		r.Post("/belt/start", s.beltStart)
		r.Post("/screen/start", s.screenStart)
		r.Post("/magnet/reset", s.magnetReset)
		r.Post("/chute/reset", s.chuteReset)
		r.Post("/jaw/start", s.jawStart)
		r.Post("/line/stop", s.lineStop)
		r.Post("/line/emergency", s.lineEmergency)
		r.Post("/line/restore", s.lineRestore)
		r.Post("/line/snapshot", s.lineSnapshot)
		r.Post("/level/recalibrate", s.levelRecalibrate)
		r.Post("/cone/recalibrate", s.coneRecalibrate)
		r.Post("/belt/extend", s.beltExtend)
		r.Post("/chute/set", s.chuteSet)
		r.Post("/sim/set", s.simSet)
	})
	return r
}
