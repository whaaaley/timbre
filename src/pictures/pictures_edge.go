package pictures

import "os"

// ReadFile gives a file's bytes.
func ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }

// WriteFile writes a picture into a folder that is there.
func WriteFile(path, picture string) error { return os.WriteFile(path, []byte(picture), 0o644) }

// Same says whether two paths lead to one file that is there, also through a link.
func Same(a, b string) bool {
	first, err := os.Stat(a)
	if err != nil {
		return false
	}
	second, err := os.Stat(b)
	return err == nil && os.SameFile(first, second)
}
