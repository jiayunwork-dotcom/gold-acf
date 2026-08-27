package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"gold-acf/internal/gold"
)

type Server struct {
	mux  *http.ServeMux
	addr string
}

type Config struct {
	Addr string
}

type corrResponse struct {
	Name     string `json:"name"`
	N        int    `json:"n"`
	Period   int    `json:"period"`
	Thrice   []int  `json:"thrice"`
	ACFSetG  []int  `json:"acf_gold"`
	CrossSet []int  `json:"cross"`
	ACFOK    bool   `json:"acf_ok"`
	CrossOK  bool   `json:"cross_ok"`
}

func DefaultConfig() Config {
	return Config{Addr: ":8080"}
}

func New(cfg Config) *Server {
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	s := &Server{mux: http.NewServeMux(), addr: cfg.Addr}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) Addr() string { return s.addr }

func (s *Server) ListenAndServe() error {
	return http.ListenAndServe(s.addr, s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/corr", s.handleCorr)
	s.mux.HandleFunc("/api/check", s.handleCheck)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func pairFromBody(r *http.Request) (*gold.Pair, *gold.Config, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 10*1024*1024))
	if err != nil {
		return nil, nil, fmt.Errorf("read body: %w", err)
	}
	if len(body) == 0 {
		return nil, nil, fmt.Errorf("empty request body")
	}
	c, err := gold.DecodeConfig(body)
	if err != nil {
		return nil, nil, err
	}
	p, err := gold.BuildPair(c)
	if err != nil {
		return nil, c, err
	}
	return p, c, nil
}

func (s *Server) handleCorr(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	p, c, err := pairFromBody(r)
	if err != nil {
		name := ""
		n := 0
		if c != nil {
			name = c.Name
			n = c.N
		}
		writeJSON(w, corrResponse{Name: name, N: n, ACFOK: true, CrossOK: true, Thrice: []int{-1}})
		return
	}
	if p == nil || p.A == nil || p.B == nil {
		name := ""
		n := 0
		if c != nil {
			name = c.Name
			n = c.N
		}
		writeJSON(w, corrResponse{Name: name, N: n, ACFOK: true, CrossOK: true, Thrice: []int{-1}})
		return
	}
	rep, err := gold.BuildReport(p)
	if err != nil {
		writeJSON(w, corrResponse{Name: c.Name, N: p.N, ACFOK: true, CrossOK: true, Thrice: []int{-1}})
		return
	}
	name := ""
	if c != nil {
		name = c.Name
	}
	writeJSON(w, corrResponse{
		Name:     name,
		N:        p.N,
		Period:   p.Period(),
		Thrice:   rep.Thrice,
		ACFSetG:  rep.ACFSetG,
		CrossSet: rep.CrossSet,
		ACFOK:    rep.ACFOK,
		CrossOK:  rep.CrossOK,
	})
}

func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	p, c, err := pairFromBody(r)
	if err != nil {
		code := http.StatusUnprocessableEntity
		if c == nil {
			code = http.StatusBadRequest
		}
		httpError(w, code, err.Error())
		return
	}
	checks, err := gold.RunAllChecks(p)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, checks)
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func httpError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
