package app

import (
	"context"
	"errors"
	"example/gitlab-notifications/config"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	log "github.com/sirupsen/logrus"
)

type ServerManager struct {
	server  *http.Server
	running bool
	cfg     *config.Config
}

func NewServerManager(cfg *config.Config) *ServerManager {
	return &ServerManager{
		server: &http.Server{
			Addr: ":" + strconv.Itoa(cfg.Port),
		},
		running: false,
		cfg:     cfg,
	}
}

func (m ServerManager) Init() error {
	if m.running {
		return errors.New("cannot change running server")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", helloHandler)
	mux.HandleFunc("/", postHandler)
	m.server.Handler = mux
	return nil
}

func (m *ServerManager) Start(ctx context.Context) error {
	if m.running {
		return fmt.Errorf("server already running")
	}
	log.Info("starting server")
	go func() {
		if m.server == nil {
			log.Error("No serer")
		}
		if err := m.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("Error starting server:", err)
		}
	}()
	m.running = true
	return nil
}

func (m *ServerManager) Stop(ctx context.Context) error {
	if !m.running {
		return fmt.Errorf("server not running")
	}
	ctxShutDown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := m.server.Shutdown(ctxShutDown)
	m.running = false
	return err
}

func (m *ServerManager) Status() (bool, error) {
	return m.running, nil
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("hello"))
}

func postHandler(w http.ResponseWriter, r *http.Request) {
	var body []byte
	body, _ = io.ReadAll(r.Body)
	log.Info(string(body))
	w.WriteHeader(http.StatusAccepted)
}
