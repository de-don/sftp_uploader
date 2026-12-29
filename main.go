// Command sftp_uploader uploads a screenshot to your own server over SFTP
// and puts the link into the clipboard.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gen2brain/beeep"
)

var version = "dev"

func main() {
	log.SetFlags(0)
	fromStdin := flag.Bool("r", false, "read the image from stdin instead of the clipboard")
	configPath := flag.String("c", "", "path to config.ini")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

	link, err := run(*configPath, *fromStdin, os.Stdin)
	if err != nil {
		log.Println(err)
		_ = beeep.Alert("Upload failed", err.Error(), "")
		os.Exit(1)
	}

	fmt.Println(link)
	if err := putTextToClipboard(link); err != nil {
		log.Println("could not copy the link:", err)
		_ = beeep.Alert("Image uploaded, link not copied", link, "")
		return
	}
	_ = beeep.Notify("Image uploaded", link, "")
}

func run(configPath string, fromStdin bool, stdin io.Reader) (string, error) {
	path, err := findConfig(configPath)
	if err != nil {
		return "", err
	}
	cfg, err := loadConfig(path)
	if err != nil {
		return "", fmt.Errorf("config %s: %w", path, err)
	}

	var image []byte
	if fromStdin {
		image, err = io.ReadAll(stdin)
	} else {
		image, err = getImageFromClipboard()
	}
	if err != nil {
		return "", fmt.Errorf("could not read the image: %w", err)
	}
	ext := imageExtension(image)
	if ext == "" {
		return "", errors.New("the input is not a PNG, JPEG or GIF image")
	}

	name := imageName(cfg.NamePattern, ext, time.Now())
	if err := upload(cfg, name, image); err != nil {
		return "", err
	}
	return strings.Replace(cfg.URLPattern, "%s", name, 1), nil
}
