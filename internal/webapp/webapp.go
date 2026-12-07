package webapp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"chantico/internal/webapp/internal/html"
	"chantico/internal/webapp/internal/http"
	"chantico/internal/webapp/internal/kubernetes"
)

func New() (App, error) {
	return newWithGetter(os.Getenv)
}


func newWithGetter(get envGetter) (App, error) {
	slog.Info("loading environment variables")
	cfg, err := loadConfig(get)
	if err != nil {
		return nil, err
	}
	return &app{
		cfg:            cfg,
		newKubernetes:  kubernetes.New,
		newRenderer:    html.New,
		newHTTPServer:  http.New,
		signalHandling: SignalHandling,
	}, nil
}

func (a *app) Run() error {
	slog.Info("running startup checks")
	var errs []error

	k, err := a.newKubernetes()
	if err != nil {
		errs = append(errs, err)
	}

	t, err := a.newRenderer()
	if err != nil {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	slog.Info("completed startup checks")

	ctxInterrupt, stopInterrupt := a.signalHandling()
	defer stopInterrupt()

	handler := &http.HTTPServerHandler{
		Renderer:   t,
		Kubernetes: k,
		ReadOnly:   a.cfg.ReadOnly,
	}
	serverConfig := &http.HTTPServerConfig{
		Port:              a.cfg.Port,
		ReadHeaderTimeout: 10 * time.Second,
	}
	httpServer := a.newHTTPServer(handler, serverConfig)
	httpServerErrChannel := make(chan error, 1)
	go httpServer.Run(httpServerErrChannel)

	select {
	case <-ctxInterrupt.Done():
		slog.Info("interrupt signal received, closing services within 30 seconds")
		ctxTimeout, stopTimeout := context.WithTimeout(context.Background(), 30*time.Second)
		defer stopTimeout()

		return httpServer.Stop(ctxTimeout)

	case serverErr := <-httpServerErrChannel:
		slog.Error("http server failed, closing everything", "error", serverErr)
		return serverErr
	}
}

type App interface {
	Run() error
}

type app struct {
	cfg            config
	newKubernetes  func() (*kubernetes.KubernetesClient, error)
	newRenderer    func() (*html.TemplateRenderer, error)
	newHTTPServer  func(*http.HTTPServerHandler, *http.HTTPServerConfig) *http.HTTPServer
	signalHandling func() (context.Context, context.CancelFunc)
}

type config struct {
	Port     int
	ReadOnly bool
}

type envGetter func(string) string

const DefaultPort = 8080

func loadConfig(get envGetter) (config, error) {
	port, err := loadPortConfig(get)
	if err != nil {
		return config{}, err
	}

	readOnly, err := loadReadOnlyConfig(get)
	if err != nil {
		return config{}, err
	}

	return config{
		Port:     port,
		ReadOnly: readOnly,
	}, nil
}

func loadReadOnlyConfig(get envGetter) (bool, error) {
	value := get("READ_ONLY")
	if value == "" {
		return false, nil
	}
	readOnly, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("READ_ONLY must be a boolean, got %q", value)
	}
	return readOnly, nil
}

func loadPortConfig(get envGetter) (int, error) {
	portStr := get("PORT")
	if portStr == "" {
		return DefaultPort, nil
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("PORT must be an integer between 1 and 65535, got %q", portStr)
	}
	return port, nil
}

func SignalHandling() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}
