package monitor

import (
	"context"
	"errors"
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	chserver "github.com/thomasbruninx/chisel-uds/server"
)

func RunServerMonitor(ctx context.Context, srv *chserver.Server, listenHost, listenPort string, info ServerInfo) error {
	sink := NewLogSink(4096)
	defer sink.Close()

	restoreStderr, err := RedirectStderrToSink(sink)
	if err != nil {
		return fmt.Errorf("redirect stderr: %w", err)
	}
	defer func() {
		_ = restoreStderr()
	}()

	srv.Debug = true

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	serverDone := make(chan error, 1)
	go func() {
		serverDone <- srv.Run(listenHost, listenPort)
		close(serverDone)
	}()

	onQuit := func() {
		cancel()
		_ = srv.Close()
	}

	program := tea.NewProgram(NewModel(info, sink.Lines(), serverDone, onQuit, srv.MonitorSnapshot), tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		onQuit()
		return fmt.Errorf("run monitor ui: %w", err)
	}

	onQuit()
	select {
	case err := <-serverDone:
		if err != nil {
			return fmt.Errorf("server stopped: %w", err)
		}
		return nil
	case <-time.After(3 * time.Second):
		return errors.New("timeout waiting for server shutdown")
	}
}
