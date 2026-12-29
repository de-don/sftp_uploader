package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/ini.v1"
)

type config struct {
	Host, Port         string
	Username, Password string
	KeyFile            string
	KnownHosts         string
	NamePattern        string
	UploadDirectory    string
	URLPattern         string
}

// findConfig returns the explicit path, then ~/.config/sftp_uploader/config.ini,
// then config.ini next to the executable (the location used up to v1.2).
func findConfig(explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	var candidates []string
	if dir, err := os.UserConfigDir(); err == nil {
		candidates = append(candidates, filepath.Join(dir, "sftp_uploader", "config.ini"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, ".config", "sftp_uploader", "config.ini"))
	}
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "config.ini"))
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("no config.ini found, looked in: %s", strings.Join(candidates, ", "))
}

func loadConfig(path string) (config, error) {
	file, err := ini.LoadSources(ini.LoadOptions{
		IgnoreInlineComment:         true,
		UnescapeValueCommentSymbols: true,
	}, path)
	if err != nil {
		return config{}, err
	}
	get := func(section, key, fallback string) string {
		return file.Section(section).Key(key).MustString(fallback)
	}
	c := config{
		Host:            get("server", "host", ""),
		Port:            get("server", "port", "22"),
		KnownHosts:      expandHome(get("server", "known_hosts", "~/.ssh/known_hosts")),
		Username:        get("credentials", "username", ""),
		Password:        get("credentials", "password", ""),
		KeyFile:         expandHome(get("credentials", "key_file", "")),
		NamePattern:     get("other", "name_pattern", "screen_2006-01-02_15-04-05"),
		UploadDirectory: get("other", "upload_directory", "."),
		URLPattern:      get("other", "url_pattern", ""),
	}
	if c.Host == "" || c.Username == "" {
		return c, errors.New("server.host and credentials.username are required")
	}
	if !strings.Contains(c.URLPattern, "%s") {
		return c, errors.New("other.url_pattern must contain %s for the file name")
	}
	return c, nil
}

func expandHome(path string) string {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, rest)
		}
	}
	return path
}
