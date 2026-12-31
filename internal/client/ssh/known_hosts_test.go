package ssh

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"net"
	"os"
	"os/user"
	"path/filepath"
	"testing"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

func newHostKey(t *testing.T) ssh.PublicKey {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// unsupportedKeyLine returns a known_hosts line with a key type that
// x/crypto/ssh cannot parse.
func unsupportedKeyLine(host, keyType string) string {
	blob := ssh.Marshal(struct {
		Type string
		Key  []byte
	}{keyType, make([]byte, 32)})
	return host + " " + keyType + " " + base64.StdEncoding.EncodeToString(blob)
}

func writeKnownHosts(t *testing.T, content string) (*user.User, string) {
	t.Helper()
	home := t.TempDir()
	path := filepath.Join(home, ".ssh", "known_hosts")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return &user.User{HomeDir: home}, path
}

func TestKnownHostsWithUnsupportedKeyType(t *testing.T) {
	logger := log.New(io.Discard, "", 0)
	remote := &net.TCPAddr{IP: net.IPv4(100, 64, 0, 1), Port: 22}
	known, changed := newHostKey(t), newHostKey(t)

	tests := []struct {
		name string
		line string
	}{
		{"ML-DSA hybrid", unsupportedKeyLine("other", "ssh-mldsa44-ed25519")},
		{"unknown future type", unsupportedKeyLine("other", "ssh-future@example.com")},
		{"revoked key", "@revoked " + unsupportedKeyLine("*", "ssh-future@example.com")},
		{"invalid base64", "other ssh-ed25519 !!!"},
		{"incomplete line", "other"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			currentUser, path := writeKnownHosts(t, "# comment\n"+tt.line+"\n"+knownhosts.Line([]string{"srv"}, known)+"\n")
			callback, err := CreateKnownHostsCallback(currentUser, logger)
			if err != nil {
				t.Fatalf("CreateKnownHostsCallback() error = %v", err)
			}

			if err := callback("srv:22", remote, known); err != nil {
				t.Errorf("known key rejected: %v", err)
			}

			err = callback("srv:22", remote, changed)
			var keyErr *knownhosts.KeyError
			if !errors.As(err, &keyErr) || len(keyErr.Want) != 1 {
				t.Fatalf("changed key: got error %v, want a KeyError with one known key", err)
			}
			if got := keyErr.Want[0]; got.Filename != path || got.Line != 3 {
				t.Errorf("offending key at %s:%d, want %s:3", got.Filename, got.Line, path)
			}
		})
	}
}

// A file that still cannot be parsed must not turn every host into a new one.
func TestKnownHostsUnparseable(t *testing.T) {
	currentUser, _ := writeKnownHosts(t, "|1|broken "+string(ssh.MarshalAuthorizedKey(newHostKey(t))))
	if _, err := CreateKnownHostsCallback(currentUser, log.New(io.Discard, "", 0)); err == nil {
		t.Error("expected an error for an unparseable known_hosts file")
	}
}

func TestKnownHostsRevokedWithUnsupportedEntry(t *testing.T) {
	key := newHostKey(t)
	mixed := unsupportedKeyLine("other", "ssh-future@example.com") + "\n@revoked " + knownhosts.Line([]string{"*"}, key) + "\n"
	currentUser, path := writeKnownHosts(t, mixed)
	callback, err := CreateKnownHostsCallback(currentUser, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatal(err)
	}
	err = callback("srv:22", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 22}, key)
	var revoked *knownhosts.RevokedError
	if !errors.As(err, &revoked) || revoked.Revoked.Filename != path || revoked.Revoked.Line != 2 {
		t.Fatalf("expected revoked key at %s:2, got %v", path, err)
	}
}

func TestKnownHostsOnlyInvalidEntries(t *testing.T) {
	for _, line := range []string{"srv ssh-ed25519 !!!", unsupportedKeyLine("srv", "ssh-future@example.com")} {
		currentUser, _ := writeKnownHosts(t, line+"\n")
		if _, err := CreateKnownHostsCallback(currentUser, log.New(io.Discard, "", 0)); err == nil {
			t.Error("expected invalid known_hosts to stop verification")
		}
	}
}

func TestPipedInputCannotAcceptUnknownKey(t *testing.T) {
	currentUser, path := writeKnownHosts(t, "")
	pipe, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pipe.Close()
	if _, err = writer.WriteString("yes\n"); err != nil {
		t.Fatal(err)
	}
	writer.Close()
	old := os.Stdin
	os.Stdin = pipe
	defer func() { os.Stdin = old }()
	cb, err := CreateKnownHostsCallback(currentUser, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := cb("srv:22", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 22}, newHostKey(t)); err == nil {
		t.Fatal("accepted piped confirmation")
	}
	after, err := os.ReadFile(path)
	if err != nil || string(before) != string(after) {
		t.Fatal("known_hosts changed")
	}
}

func TestUnrelatedHostConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte("Host other\n StrictHostKeyChecking no\n IdentityFile wrong\nHost target\n User alice\n"), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := parseSSHConfig(path, "target")
	if err != nil {
		t.Fatal(err)
	}
	if c.User != "alice" || c.IdentityFile != "" || c.HostKeyChecking != "" {
		t.Fatal("unrelated host options applied")
	}
}
