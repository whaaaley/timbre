package pictures

import (
	"errors"
	"io/fs"
	"os"
	"strings"
)

// ReadFile gives a file's bytes.
func ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }

// WriteFile writes a picture into a folder that is there. The old one goes first, so a second name of it keeps what it holds.
func WriteFile(path, picture string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.WriteFile(path, []byte(picture), 0o644)
}

// Link gives the first part of a path that is a link, or nothing.
func Link(path string) string {
	names := strings.Split(path, "/")
	for at := range names {
		part := strings.Join(names[:at+1], "/")
		// Windows shows some of its links as irregular files.
		if info, err := os.Lstat(part); err == nil && info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return part
		}
	}
	return ""
}
