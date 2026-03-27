package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	conf "http-tcpudp-tunnel/internal/config"
	"http-tcpudp-tunnel/internal/monitor"

	chserver "github.com/thomasbruninx/chisel-uds/server"
	"github.com/jpillora/opts"
)

type serverSettings struct {
	ListenHost  string
	ListenPort  string
	Auth        string
	Reverse     bool
	OTELEnabled bool
	OTELHost    string
	OTELPort    int
}

func loadServerSettings(path string) (serverSettings, error) {
	values, err := conf.ParseFile(path)
	if err != nil {
		return serverSettings{}, err
	}

	reverse, err := values.Bool("reverse", false)
	if err != nil {
		return serverSettings{}, err
	}
	otelEnabled, err := values.Bool("otel_enabled", false)
	if err != nil {
		return serverSettings{}, err
	}
	otelPort, err := values.Int("otel_port", 4318)
	if err != nil {
		return serverSettings{}, err
	}

	s := serverSettings{
		ListenHost:  values.Last("listen_host", "0.0.0.0"),
		ListenPort:  values.Last("listen_port", "8080"),
		Auth:        values.Last("auth", "demo:demo"),
		Reverse:     reverse,
		OTELEnabled: otelEnabled,
		OTELHost:    "127.0.0.1",
		OTELPort:    otelPort,
	}
	s.OTELHost = values.Last("otel_host", "127.0.0.1")
	if s.ListenPort == "" {
		return serverSettings{}, fmt.Errorf("listen_port must not be empty")
	}
	if strings.TrimSpace(s.OTELHost) == "" {
		return serverSettings{}, fmt.Errorf("otel_host must not be empty")
	}
	if s.OTELPort <= 0 || s.OTELPort > 65535 {
		return serverSettings{}, fmt.Errorf("otel_port must be between 1 and 65535")
	}
	return s, nil
}

type serverCLI struct {
	Config     string `opts:"name=config,short=c" help:"path to server config file"`
	ListenHost string `opts:"name=listen-host" help:"server listen host"`
	ListenPort string `opts:"name=listen-port" help:"server listen port"`
	Auth       string `opts:"name=auth" help:"auth in user:pass format"`
	Reverse    bool   `opts:"name=reverse" help:"allow reverse remotes from clients"`
	Monitor    bool   `opts:"name=monitor" help:"run interactive monitor TUI"`
	OTEL       bool   `opts:"name=otel" help:"enable OpenTelemetry export"`
	OTELHost   string `opts:"name=otel-host" help:"OpenTelemetry OTLP/HTTP host"`
	OTELPort   int    `opts:"name=otel-port" help:"OpenTelemetry OTLP/HTTP port"`
}

func resolveConfigPath(args []string, fallback string) string {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "--config=") {
			return strings.TrimPrefix(arg, "--config=")
		}
		if arg == "--config" || arg == "-c" {
			if i+1 < len(args) {
				return args[i+1]
			}
			return fallback
		}
	}
	return fallback
}

func hasHelpArg(args []string) bool {
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			return true
		}
	}
	return false
}

func resolveOTELOptions(settings serverSettings, cli serverCLI) (enabled bool, endpoint string, err error) {
	host := strings.TrimSpace(cli.OTELHost)
	if host == "" {
		host = strings.TrimSpace(settings.OTELHost)
	}
	if host == "" {
		host = strings.TrimSpace(cli.ListenHost)
	}
	if host == "" {
		return false, "", fmt.Errorf("otel-host must not be empty")
	}
	if cli.OTELPort <= 0 || cli.OTELPort > 65535 {
		return false, "", fmt.Errorf("otel-port must be between 1 and 65535")
	}
	enabled = settings.OTELEnabled || cli.OTEL
	endpoint = fmt.Sprintf("http://%s:%d", host, cli.OTELPort)
	return enabled, endpoint, nil
}

func main() {
	defaultConfigPath := "server.conf"
	confPath := resolveConfigPath(os.Args[1:], defaultConfigPath)

	settings := serverSettings{
		ListenHost:  "0.0.0.0",
		ListenPort:  "8080",
		Auth:        "demo:demo",
		Reverse:     false,
		OTELEnabled: false,
		OTELHost:    "127.0.0.1",
		OTELPort:    4318,
	}
	var err error
	if !hasHelpArg(os.Args[1:]) {
		settings, err = loadServerSettings(confPath)
		if err != nil {
			log.Fatalf("load server config (%s): %v", confPath, err)
		}
	}

	cli := serverCLI{
		Config:     confPath,
		ListenHost: settings.ListenHost,
		ListenPort: settings.ListenPort,
		Auth:       settings.Auth,
		Reverse:    settings.Reverse,
		OTEL:       settings.OTELEnabled,
		OTELHost:   settings.OTELHost,
		OTELPort:   settings.OTELPort,
	}
	opts.New(&cli).
		Name("chisel-server").
		Summary("Simple chisel server example with config-file defaults and CLI overrides.").
		Parse()

	if cli.ListenPort == "" {
		log.Fatalf("listen-port must not be empty")
	}
	otelEnabled, otelEndpoint, err := resolveOTELOptions(settings, cli)
	if err != nil {
		log.Fatalf("%v", err)
	}
	if otelEnabled {
		log.Printf("otel: enabled (otlp/http endpoint %s)", otelEndpoint)
	} else {
		log.Printf("otel: disabled")
	}

	cfg := &chserver.Config{
		Auth:         cli.Auth,
		Reverse:      cli.Reverse,
		OTELEnabled:  otelEnabled,
		OTELEndpoint: otelEndpoint,
	}

	srv, err := chserver.NewServer(cfg)
	if err != nil {
		log.Fatalf("create server: %v", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()

	log.Printf("config: loaded %s", cli.Config)

	if cli.Monitor {
		info := monitor.ServerInfo{
			ConfigPath: cli.Config,
			ListenHost: cli.ListenHost,
			ListenPort: cli.ListenPort,
			Auth:       cli.Auth,
			Reverse:    cli.Reverse,
		}
		if err := monitor.RunServerMonitor(ctx, srv, cli.ListenHost, cli.ListenPort, info); err != nil {
			log.Fatalf("monitor stopped: %v", err)
		}
		return
	}

	if err := srv.Run(cli.ListenHost, cli.ListenPort); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
