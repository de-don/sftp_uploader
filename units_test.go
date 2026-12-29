package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func write(t *testing.T, path, text string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestImageExtension(t *testing.T) {
	cases := map[string]string{
		"\x89PNG\r\n\x1a\nx": "png",
		"\xff\xd8\xffx":      "jpg",
		"GIF87ax":            "gif",
		"GIF89ax":            "gif",
		"<svg/>":             "",
		"\x89PN":             "",
		"":                   "",
	}
	for data, want := range cases {
		if got := imageExtension([]byte(data)); got != want {
			t.Errorf("imageExtension(%q) = %q, want %q", data, got, want)
		}
	}
}

func TestImageName(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	first := imageName("screen_2006-01-02_15-04-05", "jpg", now)
	if !regexp.MustCompile(`^screen_2026-01-02_03-04-05_[a-zA-Z]{8}\.jpg$`).MatchString(first) {
		t.Fatalf("unexpected name %q", first)
	}
	if second := imageName("screen_2006-01-02_15-04-05", "jpg", now); second == first {
		t.Fatalf("names are not random: %q", first)
	}
}

func TestLoadConfig(t *testing.T) {
	minimal := "[server]\nhost = h\n[credentials]\nusername = u\n[other]\nurl_pattern = \"http://h/%s\"\n"
	c, err := loadConfig(write(t, filepath.Join(t.TempDir(), "c.ini"), minimal))
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "22" || c.UploadDirectory != "." || c.NamePattern == "" {
		t.Fatalf("wrong defaults: %+v", c)
	}

	special := strings.Replace(minimal, "username = u", "username = u\npassword = a#b;c", 1)
	c, err = loadConfig(write(t, filepath.Join(t.TempDir(), "c.ini"), special))
	if err != nil || c.Password != "a#b;c" {
		t.Fatalf("password with # and ; = %q, %v", c.Password, err)
	}

	for name, text := range map[string]string{
		"no host":      strings.Replace(minimal, "host = h", "", 1),
		"no user":      strings.Replace(minimal, "username = u", "", 1),
		"no %s in url": strings.Replace(minimal, "%s", "x", 1),
	} {
		if _, err := loadConfig(write(t, filepath.Join(t.TempDir(), "c.ini"), text)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestFindConfig(t *testing.T) {
	if got, err := findConfig("/explicit.ini"); err != nil || got != "/explicit.ini" {
		t.Fatalf("explicit path: %q, %v", got, err)
	}

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	if _, err := findConfig(""); err == nil {
		t.Fatal("found a config in an empty home")
	}
	want := write(t, filepath.Join(home, ".config", "sftp_uploader", "config.ini"), "")
	if got, err := findConfig(""); err != nil || got != want {
		t.Fatalf("findConfig = %q, %v, want %q", got, err, want)
	}
}

func TestExpandHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if got := expandHome("~/.ssh/id"); got != filepath.Join(home, ".ssh", "id") {
		t.Errorf("expandHome = %q", got)
	}
	if got := expandHome("/etc/x"); got != "/etc/x" {
		t.Errorf("absolute path changed: %q", got)
	}
}

func TestAuthMethods(t *testing.T) {
	t.Setenv("SSH_AUTH_SOCK", "")
	if _, err := authMethods(config{}); err == nil {
		t.Fatal("no credentials accepted")
	}

	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(key, "")
	if err != nil {
		t.Fatal(err)
	}
	file := write(t, filepath.Join(t.TempDir(), "id"), string(pem.EncodeToMemory(block)))
	methods, err := authMethods(config{KeyFile: file, Password: "p"})
	if err != nil || len(methods) != 2 {
		t.Fatalf("key and password: %d methods, %v", len(methods), err)
	}

	bad := write(t, filepath.Join(t.TempDir(), "bad"), "not a key")
	if _, err := authMethods(config{KeyFile: bad}); err == nil {
		t.Fatal("broken key accepted")
	}
	if _, err := authMethods(config{KeyFile: "/no/such/key"}); err == nil {
		t.Fatal("missing key accepted")
	}
}

func TestUploadErrors(t *testing.T) {
	t.Setenv("SSH_AUTH_SOCK", "")
	dir := t.TempDir()
	host, port := server(t)

	cfg := writeConfig(t, host, port, dir)
	c, err := loadConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	c.UploadDirectory = filepath.Join(dir, "missing")
	if err := upload(c, "a.png", png); err == nil || !strings.Contains(err.Error(), "create ") {
		t.Fatalf("missing remote directory: %v", err)
	}

	c.Port = "1"
	if err := upload(c, "a.png", png); err == nil || !strings.Contains(err.Error(), "connect to ") {
		t.Fatalf("closed port: %v", err)
	}
}
