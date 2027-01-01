package pictures

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ReadFile gives a file's bytes.
func ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }

// WriteFile writes a picture beside its place and then moves it there, so a failure leaves what was there as it was.
func WriteFile(path, picture string) error {
	fresh, err := os.CreateTemp(filepath.Dir(path), ".timbre-*")
	if err != nil {
		return err
	}
	_, err = fresh.WriteString(picture)
	if err = errors.Join(err, fresh.Chmod(0o644), fresh.Close()); err == nil {
		err = os.Rename(fresh.Name(), path)
	}
	if err != nil {
		return errors.Join(fmt.Errorf("%s can't be written: %w", path, err), os.Remove(fresh.Name()))
	}
	return nil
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
