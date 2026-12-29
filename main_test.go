package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

var png = []byte("\x89PNG\r\n\x1a\nfake")

// server starts a throwaway SFTP server on localhost.
func server(t *testing.T) (host, port string) {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{PasswordCallback: func(ssh.ConnMetadata, []byte) (*ssh.Permissions, error) { return nil, nil }}
	cfg.AddHostKey(signer)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go serve(c, cfg)
		}
	}()
	host, port, _ = net.SplitHostPort(l.Addr().String())
	return host, port
}

func serve(c net.Conn, cfg *ssh.ServerConfig) {
	_, channels, requests, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(requests)
	for newChannel := range channels {
		ch, reqs, err := newChannel.Accept()
		if err != nil {
			return
		}
		go func() {
			for r := range reqs {
				r.Reply(r.Type == "subsystem", nil)
			}
		}()
		s, err := sftp.NewServer(ch)
		if err != nil {
			return
		}
		go func() { s.Serve(); ch.Close() }()
	}
}

func writeConfig(t *testing.T, host, port, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "config.ini")
	text := "[server]\nhost = " + host + "\nport = " + port +
		"\nknown_hosts = " + filepath.Join(dir, "known_hosts") +
		"\n[credentials]\nusername = u\npassword = p\n[other]\nupload_directory = " + dir +
		"\nurl_pattern = \"http://example.com/%s\"\n"
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestUploadAndHostKey(t *testing.T) {
	t.Setenv("SSH_AUTH_SOCK", "")
	dir := t.TempDir()
	host, port := server(t)
	cfg := writeConfig(t, host, port, dir)

	for range 2 { // first use remembers the key, second verifies it
		link, err := run(cfg, true, bytes.NewReader(png))
		if err != nil {
			t.Fatal(err)
		}
		name := strings.TrimPrefix(link, "http://example.com/")
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !bytes.Equal(got, png) {
			t.Fatalf("uploaded file %q: %v", name, err)
		}
	}

	// A server with another key at a remembered address must be rejected.
	otherHost, otherPort := server(t)
	known := filepath.Join(dir, "known_hosts")
	data, err := os.ReadFile(known)
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(known, bytes.ReplaceAll(data, []byte(":"+port), []byte(":"+otherPort)), 0o600)
	cfg = writeConfig(t, otherHost, otherPort, dir)
	if _, err := run(cfg, true, bytes.NewReader(png)); err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("changed host key accepted: %v", err)
	}
}

func TestRejectsNonImage(t *testing.T) {
	cfg := writeConfig(t, "127.0.0.1", "1", t.TempDir())
	if _, err := run(cfg, true, strings.NewReader("hello")); err == nil {
		t.Fatal("text accepted as an image")
	}
}

func TestExampleConfig(t *testing.T) {
	c, err := loadConfig("config.example.ini")
	if err != nil {
		t.Fatal(err)
	}
	if c.URLPattern != "http://example.com/%s" || c.Port != "22" {
		t.Fatalf("unexpected config: %+v", c)
	}
}
