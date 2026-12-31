package main

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"tailscale.com/ipn/store/mem"
)

func TestTailscaleIdentity(t *testing.T) {
	base := t.TempDir()
	persistent := filepath.Join(base, "saved")
	cfg := tailnetOptions{dir: persistent, controlURL: "http://127.0.0.1", ephemeral: true}
	for range 2 {
		srv, err := cfg.server()
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(srv.Dir)
		if _, ok := srv.Store.(*mem.Store); !ok || !srv.Ephemeral || srv.Dir == persistent || srv.ControlURL != cfg.controlURL {
			t.Fatal("ephemeral state must be isolated")
		}
		if _, err := os.Stat(persistent); !os.IsNotExist(err) {
			t.Fatal("persistent path was touched")
		}
	}
	cfg.ephemeral = false
	srv, err := cfg.server()
	if err != nil {
		t.Fatal(err)
	}
	if srv.Ephemeral || srv.Store != nil || srv.Dir != persistent {
		t.Fatal("unexpected persistent defaults")
	}
}

func TestSOCKSRejectUnsupportedAuth(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	client.SetDeadline(time.Now().Add(2 * time.Second))
	go handleSOCKS5(nil, server, false, nil)
	if _, err := client.Write([]byte{5, 1, 2}); err != nil {
		t.Fatal(err)
	}
	var reply [2]byte
	if _, err := io.ReadFull(client, reply[:]); err != nil || reply != [2]byte{5, 255} {
		t.Fatalf("response %v: %v", reply, err)
	}
}
