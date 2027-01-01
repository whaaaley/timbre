package pictures

import (
	"os"
	"path/filepath"
)

// ReadFile gives a file's bytes.
func ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }

// WriteFile writes a picture into a folder that is there.
func WriteFile(path, picture string) error { return os.WriteFile(path, []byte(picture), 0o644) }

// Same says whether two paths lead to one place, also through a link, and also before a file is there.
func Same(a, b string) bool {
	if place(a) == place(b) {
		return true
	}
	first, err := os.Stat(a)
	if err != nil {
		return false
	}
	second, err := os.Stat(b)
	return err == nil && os.SameFile(first, second)
}

// place is where a path leads once the links in it are followed.
func place(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	folder, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return filepath.Clean(path)
	}
	return filepath.Join(folder, filepath.Base(path))
}

// Link says whether a path itself is a link to somewhere else.
func Link(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&os.ModeSymlink != 0
}
