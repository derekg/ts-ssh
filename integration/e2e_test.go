//go:build integration

package integration

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"tailscale.com/tsnet"
	"tailscale.com/tstest/integration"
	"tailscale.com/tstest/integration/testcontrol"
	"tailscale.com/types/logger"
)

func TestCLI(t *testing.T) {
	if os.Getenv("TS_SSH_FIXTURE") != "1" {
		t.Fatal("run make test-integration inside the isolated fixture")
	}
	ctrl := &testcontrol.Server{DERPMap: integration.RunDERPAndSTUN(t, logger.Discard, "127.0.0.1"), Logf: logger.Discard}
	ctrl.HTTPTestServer = httptest.NewUnstartedServer(ctrl)
	ctrl.HTTPTestServer.Start()
	defer ctrl.HTTPTestServer.Close()
	url := ctrl.HTTPTestServer.URL
	peer := &tsnet.Server{Hostname: "fixture", Dir: t.TempDir(), ControlURL: url, Logf: logger.Discard, UserLogf: logger.Discard}
	defer peer.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	if _, err := peer.Up(ctx); err != nil {
		t.Fatal(err)
	}
	ipv4, ipv6 := peer.TailscaleIPs()
	host := ipv4.String()
	ln, err := peer.Listen("tcp", ":22")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go bridge(c)
		}
	}()
	state := t.TempDir()
	command := func(args ...string) *exec.Cmd {
		flags := []string{"-control-url", url, "-tsnet-dir", state, "-i", "/tmp/id", "-l", "tester", "-T"}
		return exec.CommandContext(ctx, "/suite/client", append(flags, args...)...)
	}
	read := func(path string) []byte {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	write := func(path string, b []byte) {
		t.Helper()
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	known := "/tmp/home/.ssh/known_hosts"
	key := string(read("/tmp/host.pub"))
	trusted := []byte(host + "," + ipv6.String() + " " + key)
	write(known, trusted)
	run := func(args ...string) string {
		t.Helper()
		var stderr bytes.Buffer
		cmd := command(args...)
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%v: %v: %s", args, err, stderr.String())
		}
		return string(out)
	}
	for _, addr := range []string{host, "[" + ipv6.String() + "]"} {
		if got := run(addr, "printf ready"); got != "ready" {
			t.Fatalf("%s returned %q", addr, got)
		}
	}
	t.Log("IPv4 and IPv6 command execution passed")
	for _, tc := range []struct{ line, want string }{
		{host + " " + string(read("/tmp/id.pub")), "key mismatch"},
		{"@revoked * " + key, "key is revoked"},
	} {
		write(known, []byte(tc.line))
		out, err := command(host, "true").CombinedOutput()
		if err == nil || !strings.Contains(string(out), tc.want) {
			t.Fatalf("expected %q: %v, %s", tc.want, err, out)
		}
	}
	write(known, trusted)
	t.Log("changed and revoked host keys rejected")
	src, dst := "/tmp/src", "/tmp/dst"
	data := bytes.Repeat([]byte{0, 10, 255, 13, 1}, 65537)
	write(src, data)
	run("-scp", src, host+":/tmp/upload")
	run("-scp", host+":/tmp/upload", dst)
	if !bytes.Equal(read(dst), data) {
		t.Fatal("SCP round trip corrupted data")
	}
	for _, name := range []string{"missing", "interrupted"} {
		out, err := command("-scp", host+":/tmp/"+name, dst).CombinedOutput()
		if err == nil || !bytes.Contains(out, []byte("error downloading file")) {
			t.Fatalf("%s download: %v %s", name, err, out)
		}
		leftovers, _ := filepath.Glob(dst + ".tmp.*")
		if !bytes.Equal(read(dst), data) || len(leftovers) > 0 {
			t.Fatalf("%s download changed destination or leaked temporary files", name)
		}
	}
	if _, err := os.Stat("/tmp/dropped"); err != nil {
		t.Fatal("interrupted transfer fixture did not run")
	}
	t.Log("SCP round trip and failed download passed")
	// All normal invocations share a node. The test controller records
	// registrations but does not implement production ephemeral expiry.
	if n := ctrl.NumNodes(); n != 2 {
		t.Fatalf("persistent login created %d nodes including peer, want 2", n)
	}
	saved := read(filepath.Join(state, "tailscaled.state"))
	verifyCleanup := func() {
		t.Helper()
		if !bytes.Equal(saved, read(filepath.Join(state, "tailscaled.state"))) {
			t.Fatal("ephemeral session changed saved login")
		}
		if dirs, err := filepath.Glob("/tmp/ts-ssh-ephemeral-*"); err != nil || len(dirs) != 0 {
			t.Fatalf("temporary directories after exit: %v, %v", dirs, err)
		}
	}
	if got := run("-ephemeral", host, "printf temporary"); got != "temporary" {
		t.Fatal(got)
	}
	verifyCleanup()
	run("-ephemeral", "-scp", host+":/tmp/upload", dst)
	if !bytes.Equal(data, read(dst)) {
		t.Fatal("ephemeral download differed")
	}
	verifyCleanup()
	if n := ctrl.NumNodes(); n != 4 {
		t.Fatalf("expected distinct temporary identities, got %d nodes", n)
	}
	failed := command("-ephemeral", host, "exit 23")
	if out, err := failed.CombinedOutput(); err == nil || failed.ProcessState.ExitCode() != 23 {
		t.Fatalf("remote status: %v %s", err, out)
	}
	verifyCleanup()
	interrupted := command("-ephemeral", host, "touch /tmp/ready; sleep 30")
	interrupted.Stderr = os.Stderr
	if err := interrupted.Start(); err != nil {
		t.Fatal(err)
	}
	defer interrupted.Process.Kill()
	for range 200 {
		if _, err := os.Stat("/tmp/ready"); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if _, err := os.Stat("/tmp/ready"); err != nil {
		t.Fatal("ephemeral command did not start")
	}
	dirs, err := filepath.Glob("/tmp/ts-ssh-ephemeral-*")
	if err != nil || len(dirs) != 1 {
		t.Fatalf("temporary state directory: %v %v", dirs, err)
	}
	if _, err := os.Stat(filepath.Join(dirs[0], "tailscaled.state")); !os.IsNotExist(err) {
		t.Fatal("ephemeral identity written to disk")
	}
	before := ctrl.NumRegisterRequests()
	if err := interrupted.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := interrupted.Wait(); err == nil {
		t.Fatal("interrupted session succeeded")
	}
	verifyCleanup()
	if ctrl.NumRegisterRequests() <= before {
		t.Fatal("expected logout request after interrupt")
	}
	t.Log("ephemeral SSH, SCP, nonzero exit and SIGTERM cleanup passed")
	testForward(t, command("-D", "127.0.0.1:1080", host, "sleep 30"))
}

func bridge(c net.Conn) {
	defer c.Close()
	remote, err := net.DialTimeout("tcp", "127.0.0.1:2222", time.Second)
	if err != nil {
		return
	}
	defer remote.Close()
	go func() { io.Copy(remote, c); remote.Close() }()
	io.Copy(c, remote)
}

func testForward(t *testing.T, cmd *exec.Cmd) {
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	var c net.Conn
	var err error
	for range 200 {
		c, err = net.DialTimeout("tcp", "127.0.0.1:1080", time.Second)
		if err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	for _, packet := range [][]byte{{5, 1, 0}, {5, 1, 0, 1, 127, 0, 0, 1, 8, 174}} {
		for _, b := range packet {
			if _, err = c.Write([]byte{b}); err != nil {
				t.Fatal(err)
			}
		}
		n := 2
		if len(packet) > 3 {
			n = 10
		}
		response := make([]byte, n)
		if _, err = io.ReadFull(c, response); err != nil || response[0] != 5 || response[1] != 0 {
			t.Fatalf("SOCKS reply %v: %v", response, err)
		}
	}
	banner, err := bufio.NewReader(c).ReadString('\n')
	if err != nil || !strings.HasPrefix(banner, "SSH-2.0-OpenSSH") {
		t.Fatalf("forwarded banner %q: %v", banner, err)
	}
}
