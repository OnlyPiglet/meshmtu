package web

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/onlypiglet/meshmtu/internal/mesh"
)

//go:embed templates/*
var templatesFS embed.FS

type Server struct {
	addr        string
	coordinator *mesh.Coordinator
	server      *http.Server
}

func NewServer(addr string, coordinator *mesh.Coordinator) *Server {
	return &Server{
		addr:        addr,
		coordinator: coordinator,
	}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()

	// Prometheus metrics endpoint
	mux.Handle("/metrics", promhttp.Handler())

	// Health check endpoint
	mux.HandleFunc("/health", s.handleHealth)

	// Status page
	mux.HandleFunc("/", s.handleIndex)

	s.server = &http.Server{
		Addr:    s.addr,
		Handler: mux,
	}

	log.Printf("Starting HTTP server on %s", s.addr)
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	if s.server != nil {
		return s.server.Shutdown(ctx)
	}
	return nil
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "OK\n")
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFS(templatesFS, "templates/index.html")
	if err != nil {
		http.Error(w, "Failed to load template", http.StatusInternalServerError)
		log.Printf("Template error: %v", err)
		return
	}

	status := s.coordinator.GetStatus()

	type NodeInfo struct {
		Name      string
		Target    string
		MTU       int
		Success   bool
		LastProbe time.Time
		Duration  time.Duration
		Status    string
	}

	var nodes []NodeInfo
	for _, node := range status {
		mtu, success, lastProbe, duration, _ := node.Get()
		
		statusStr := "UP"
		if !success {
			statusStr = "DOWN"
		}

		nodes = append(nodes, NodeInfo{
			Name:      node.Name,
			Target:    node.Target,
			MTU:       mtu,
			Success:   success,
			LastProbe: lastProbe,
			Duration:  duration,
			Status:    statusStr,
		})
	}

	data := struct {
		Nodes []NodeInfo
		Now   time.Time
	}{
		Nodes: nodes,
		Now:   time.Now(),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Template execution error: %v", err)
	}
}

