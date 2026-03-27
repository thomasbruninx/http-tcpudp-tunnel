package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	conf "http-tcpudp-tunnel/internal/config"

	chclient "github.com/thomasbruninx/chisel-uds/client"
	"github.com/jpillora/opts"
)

type clientSettings struct {
	ServerURL        string
	Auth             string
	KeepAliveSeconds int
	Verbose          bool
	Remotes          []string
}

func loadClientSettings(path string) (clientSettings, error) {
	values, err := conf.ParseFile(path)
	if err != nil {
		return clientSettings{}, err
	}

	verbose, err := values.Bool("verbose", true)
	if err != nil {
		return clientSettings{}, err
	}
	keepAliveSeconds, err := values.Int("keepalive_seconds", 25)
	if err != nil {
		return clientSettings{}, err
	}

	remotes := values.All("remote")
	if len(remotes) == 0 {
		if combined := values.Last("remotes", ""); combined != "" {
			for _, item := range strings.Split(combined, ",") {
				item = strings.TrimSpace(item)
				if item != "" {
					remotes = append(remotes, item)
				}
			}
		}
	}
	if len(remotes) == 0 {
		return clientSettings{}, fmt.Errorf("at least one remote is required (use remote=...)")
	}

	return clientSettings{
		ServerURL:        values.Last("server_url", "http://127.0.0.1:8080"),
		Auth:             values.Last("auth", "demo:demo"),
		KeepAliveSeconds: keepAliveSeconds,
		Verbose:          verbose,
		Remotes:          remotes,
	}, nil
}

type clientCLI struct {
	Config           string   `opts:"name=config,short=c" help:"path to client config file"`
	ServerURL        string   `opts:"name=server-url" help:"chisel server URL"`
	Auth             string   `opts:"name=auth" help:"auth in user:pass format"`
	KeepAliveSeconds int      `opts:"name=keepalive-seconds" help:"keepalive interval in seconds"`
	Verbose          bool     `opts:"name=verbose" help:"enable verbose client logs"`
	Remotes          []string `opts:"name=remote" help:"remote tunnel definition (repeatable)"`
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

func main() {
	defaultConfigPath := "client.conf"
	confPath := resolveConfigPath(os.Args[1:], defaultConfigPath)

	settings := clientSettings{
		ServerURL:        "http://127.0.0.1:8080",
		Auth:             "demo:demo",
		KeepAliveSeconds: 25,
		Verbose:          true,
		Remotes:          nil,
	}
	var err error
	if !hasHelpArg(os.Args[1:]) {
		settings, err = loadClientSettings(confPath)
		if err != nil {
			log.Fatalf("load client config (%s): %v", confPath, err)
		}
	}

	cliFlags := clientCLI{
		Config:           confPath,
		ServerURL:        settings.ServerURL,
		Auth:             settings.Auth,
		KeepAliveSeconds: settings.KeepAliveSeconds,
		Verbose:          settings.Verbose,
		Remotes:          nil,
	}
	opts.New(&cliFlags).
		Name("chisel-client").
		Summary("Simple chisel client example with config-file defaults and CLI overrides.").
		Parse()

	finalRemotes := cliFlags.Remotes
	if len(finalRemotes) == 0 {
		finalRemotes = settings.Remotes
	}
	if len(finalRemotes) == 0 {
		log.Fatalf("at least one --remote is required (or set remote= in %s)", cliFlags.Config)
	}

	cfg := &chclient.Config{
		Server:    cliFlags.ServerURL,
		Auth:      cliFlags.Auth,
		KeepAlive: time.Duration(cliFlags.KeepAliveSeconds) * time.Second,
		Verbose:   cliFlags.Verbose,
		Remotes:   finalRemotes,
	}

	cli, err := chclient.NewClient(cfg)
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	log.Printf("loaded config: %s", cliFlags.Config)
	log.Printf("starting chisel client -> %s", cliFlags.ServerURL)
	for _, r := range finalRemotes {
		log.Printf("remote: %s", r)
	}

	if err := cli.Start(ctx); err != nil {
		log.Fatalf("start client: %v", err)
	}

	if err := cli.Wait(); err != nil {
		log.Fatalf("client stopped: %v", err)
	}
}
