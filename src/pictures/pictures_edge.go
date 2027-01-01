package pictures

import "os"

// ReadFile gives a file's bytes.
func ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }

// WriteFile writes a picture into a folder that is there.
func WriteFile(path, picture string) error { return os.WriteFile(path, []byte(picture), 0o644) }
