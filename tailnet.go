package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"tailscale.com/ipn/store/mem"
	"tailscale.com/logtail"
	"tailscale.com/tsnet"
)

type tailnetOptions struct {
	dir, controlURL string
	ephemeral       bool
}

func (o tailnetOptions) server() (*tsnet.Server, error) {
	srv := &tsnet.Server{Dir: o.dir, Hostname: ClientName, ControlURL: o.controlURL, Ephemeral: o.ephemeral}
	if o.ephemeral {
		// tsnet still needs a directory for its log configuration and buffers.
		dir, err := os.MkdirTemp("", "ts-ssh-ephemeral-*")
		if err != nil {
			return nil, fmt.Errorf("creating temporary Tailscale directory: %w", err)
		}
		srv.Dir = dir
		srv.Store = new(mem.Store)
	} else if err := os.MkdirAll(o.dir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create tsnet directory: %w", err)
	}
	return srv, nil
}

// closeEphemeral is only called for a fresh directory created by server.
// Never log out or delete the state of a persistent node.
func closeEphemeral(srv *tsnet.Server) {
	if !srv.Ephemeral {
		return
	}
	// A signal may have canceled the session. Logout needs its own deadline.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	lc, err := srv.LocalClient()
	if err == nil {
		err = lc.Logout(ctx)
	}
	cancel()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not confirm ephemeral logout: %v\n", err)
	}
	if err := srv.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: closing Tailscale: %v\n", err)
	}
	if err := os.RemoveAll(srv.Dir); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: removing temporary Tailscale files: %v\n", err)
	}
}

func (o tailnetOptions) start(ctx context.Context, verbose bool, logger *log.Logger) (*tsnet.Server, func(), error) {
	srv, err := o.server()
	if err != nil {
		return nil, nil, err
	}
	// The CLI runs one node per process. Keep the usual process-exit
	// lifecycle for persistent logins, including queued diagnostic logs.
	cleanup := func() {}
	if o.ephemeral {
		logtail.Disable()
		cleanup = func() { closeEphemeral(srv) }
	}

	// Configure logging
	if verbose {
		srv.Logf = logger.Printf
		srv.UserLogf = logger.Printf
	} else {
		// Silent mode - only show auth URLs
		srv.Logf = func(string, ...interface{}) {}
		srv.UserLogf = func(format string, args ...interface{}) {
			msg := fmt.Sprintf(format, args...)
			if strings.Contains(msg, "https://") {
				fmt.Fprintf(os.Stderr, "\nTo authenticate, visit:\n%s\n\n", extractURL(msg))
			}
		}
	}

	if !verbose {
		fmt.Fprintf(os.Stderr, "Connecting to Tailscale...\n")
	}

	status, err := srv.Up(ctx)
	if err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("failed to bring up Tailscale: %w", err)
	}

	// Show auth URL if needed
	if status != nil && status.AuthURL != "" {
		fmt.Fprintf(os.Stderr, "\nTo authenticate, visit:\n%s\n\n", status.AuthURL)
	}

	return srv, cleanup, nil
}
