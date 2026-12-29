package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	"golang.org/x/crypto/ssh/knownhosts"
)

// hostKeyCallback checks the server key against knownHosts. An unknown host is
// trusted and remembered on first use; a changed key is rejected.
func hostKeyCallback(knownHosts string) (ssh.HostKeyCallback, error) {
	if err := os.MkdirAll(filepath.Dir(knownHosts), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(knownHosts, os.O_CREATE|os.O_RDONLY, 0o600)
	if err != nil {
		return nil, err
	}
	f.Close()
	check, err := knownhosts.New(knownHosts)
	if err != nil {
		return nil, err
	}
	return func(host string, remote net.Addr, key ssh.PublicKey) error {
		err := check(host, remote, key)
		var keyErr *knownhosts.KeyError
		if !errors.As(err, &keyErr) {
			return err
		}
		if len(keyErr.Want) > 0 {
			// The file may only list other key types for this host.
			return fmt.Errorf("host key of %s does not match %s: %w", host, knownHosts, err)
		}
		out, err := os.OpenFile(knownHosts, os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		defer out.Close()
		log.Printf("remembering the key of %s (%s)", host, ssh.FingerprintSHA256(key))
		_, err = fmt.Fprintln(out, "\n"+knownhosts.Line([]string{host}, key))
		return err
	}, nil
}

// knownKeyAlgorithms lists the key types already recorded for the host, so the
// server is asked for one we can verify.
func knownKeyAlgorithms(knownHosts, address string) []string {
	check, err := knownhosts.New(knownHosts)
	if err != nil {
		return nil
	}
	var keyErr *knownhosts.KeyError
	if !errors.As(check(address, &net.TCPAddr{}, probeKey{}), &keyErr) {
		return nil
	}
	var algorithms []string
	for _, known := range keyErr.Want {
		if t := known.Key.Type(); t == ssh.KeyAlgoRSA {
			algorithms = append(algorithms, ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256, t)
		} else {
			algorithms = append(algorithms, t)
		}
	}
	return algorithms
}

// probeKey matches nothing and makes knownhosts report the recorded keys.
type probeKey struct{}

func (probeKey) Type() string                        { return "probe" }
func (probeKey) Marshal() []byte                     { return []byte("probe") }
func (probeKey) Verify([]byte, *ssh.Signature) error { return errors.New("probe") }

func authMethods(c config) ([]ssh.AuthMethod, error) {
	var methods []ssh.AuthMethod
	if c.KeyFile != "" {
		data, err := os.ReadFile(c.KeyFile)
		if err != nil {
			return nil, err
		}
		signer, err := ssh.ParsePrivateKey(data)
		if err != nil {
			return nil, fmt.Errorf("key %s (passphrase keys go through ssh-agent): %w", c.KeyFile, err)
		}
		methods = append(methods, ssh.PublicKeys(signer))
	}
	if c.Password != "" {
		methods = append(methods, ssh.Password(c.Password))
	}
	if socket := os.Getenv("SSH_AUTH_SOCK"); socket != "" {
		if conn, err := net.Dial("unix", socket); err == nil {
			signers, err := agent.NewClient(conn).Signers()
			if err == nil && len(signers) > 0 && c.KeyFile == "" {
				methods = append(methods, ssh.PublicKeys(signers...))
			}
		}
	}
	if len(methods) == 0 {
		return nil, errors.New("set credentials.password or credentials.key_file, or start ssh-agent")
	}
	return methods, nil
}

func upload(c config, name string, data []byte) error {
	auth, err := authMethods(c)
	if err != nil {
		return err
	}
	callback, err := hostKeyCallback(c.KnownHosts)
	if err != nil {
		return err
	}
	address := net.JoinHostPort(c.Host, c.Port)
	conn, err := ssh.Dial("tcp", address, &ssh.ClientConfig{
		User:              c.Username,
		Auth:              auth,
		HostKeyCallback:   callback,
		HostKeyAlgorithms: knownKeyAlgorithms(c.KnownHosts, address),
		Timeout:           15 * time.Second,
	})
	if err != nil {
		return fmt.Errorf("connect to %s: %w", address, err)
	}
	defer conn.Close()

	client, err := sftp.NewClient(conn)
	if err != nil {
		return fmt.Errorf("start sftp: %w", err)
	}
	defer client.Close()

	remote := path.Join(c.UploadDirectory, name)
	f, err := client.Create(remote)
	if err != nil {
		return fmt.Errorf("create %s: %w", remote, err)
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return fmt.Errorf("write %s: %w", remote, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close %s: %w", remote, err)
	}
	return nil
}
