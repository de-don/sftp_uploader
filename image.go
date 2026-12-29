package main

import (
	"bytes"
	"crypto/rand"
	"time"
)

var magic = []struct{ prefix, ext string }{
	{"\xff\xd8\xff", "jpg"},
	{"\x89PNG\r\n\x1a\n", "png"},
	{"GIF87a", "gif"},
	{"GIF89a", "gif"},
}

// imageExtension returns the file extension for the image, or "" if the data
// is not a supported image.
func imageExtension(data []byte) string {
	for _, m := range magic {
		if bytes.HasPrefix(data, []byte(m.prefix)) {
			return m.ext
		}
	}
	return ""
}

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// imageName builds "<time>_<random>.<ext>". The suffix comes from crypto/rand
// so that links to other screenshots are hard to guess.
func imageName(pattern, ext string, now time.Time) string {
	suffix := make([]byte, 8)
	if _, err := rand.Read(suffix); err != nil {
		panic(err)
	}
	for i, b := range suffix {
		suffix[i] = letters[int(b)%len(letters)]
	}
	return now.Format(pattern) + "_" + string(suffix) + "." + ext
}
