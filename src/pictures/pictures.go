// Package pictures reads timbre.json, and takes a picture's code out of the file that holds it.
package pictures

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

// What a picture looks like where no theme is named. The background is darker than the theme's own.
const (
	defaultTheme      = "one-dark-pro"
	defaultBackground = "#181c20"
)

// File is what timbre.json holds.
type File struct {
	Version  int               `json:"version"`
	Theme    string            `json:"theme"`
	Grammars map[string]string `json:"grammars"`
	Pictures []Picture         `json:"pictures"`

	// Background takes the place of the theme's own where it is not empty.
	Background string `json:"-"`
}

// Picture is one SVG and the code it shows.
type Picture struct {
	File     string `json:"file"`
	Title    string `json:"title"`
	Code     string `json:"code"`
	Block    int    `json:"block"`
	Language string `json:"language"`
}

// Parse reads timbre.json and refuses what can't be drawn. Each error says what is wrong.
func Parse(data []byte) (File, error) {
	var file File
	reader := json.NewDecoder(bytes.NewReader(data))
	reader.DisallowUnknownFields()
	if err := reader.Decode(&file); err != nil {
		return File{}, placed(data, err)
	}
	if _, err := reader.Token(); !errors.Is(err, io.EOF) {
		return File{}, errors.New("there is text after the last }")
	}
	if file.Version != 1 {
		return File{}, fmt.Errorf("version is %d, and has to be 1", file.Version)
	}
	if file.Theme == "" {
		file.Theme, file.Background = defaultTheme, defaultBackground
	}
	if file.OwnTheme() && !portable(file.Theme) {
		return File{}, outside("theme", file.Theme)
	}
	for _, name := range slices.Sorted(maps.Keys(file.Grammars)) {
		if name == "" || !portable(file.Grammars[name]) {
			return File{}, outside("the grammar of "+name, file.Grammars[name])
		}
	}
	if len(file.Pictures) == 0 {
		return File{}, errors.New("pictures names no picture")
	}
	if err := settle(file.Pictures); err != nil {
		return File{}, err
	}
	return file, file.apart()
}

// OwnTheme says whether the theme is a file of the project.
func (f File) OwnTheme() bool { return strings.HasSuffix(f.Theme, ".json") }

func settle(pictures []Picture) error {
	for at := range pictures {
		p := &pictures[at]
		if !strings.HasSuffix(p.File, ".svg") {
			return fmt.Errorf("file is %q, and has to end in .svg", p.File)
		}
		if !portable(p.File) {
			return outside("file", p.File)
		}
		for _, earlier := range pictures[:at] {
			if clash(earlier.File, p.File) {
				return fmt.Errorf("%s and %s are one place on some systems", earlier.File, p.File)
			}
		}
		if p.Title == "" || p.Code == "" || p.Language == "" {
			return fmt.Errorf("%s needs a title, its code and its language", p.File)
		}
		if !portable(p.Code) {
			return outside("code", p.Code)
		}
		if p.Block < 0 {
			return fmt.Errorf("%s: block is %d, and the first is 1", p.File, p.Block)
		}
		if p.Block > 0 && !p.markdown() {
			return fmt.Errorf("%s: block counts the blocks of a .md file, and %s is none", p.File, p.Code)
		}
		p.Block = max(p.Block, 1)
	}
	return nil
}

// Paths gives every path the settings name: first what is read, then the pictures.
func (f File) Paths() []string {
	paths := f.sources()
	for _, p := range f.Pictures {
		paths = append(paths, p.File)
	}
	return paths
}

func (f File) sources() []string {
	var paths []string
	if f.OwnTheme() {
		paths = append(paths, f.Theme)
	}
	for _, name := range slices.Sorted(maps.Keys(f.Grammars)) {
		paths = append(paths, f.Grammars[name])
	}
	for _, p := range f.Pictures {
		paths = append(paths, p.Code)
	}
	return paths
}

// apart refuses a picture that would be written over a file that is read.
func (f File) apart() error {
	for _, p := range f.Pictures {
		for _, source := range f.sources() {
			if clash(p.File, source) {
				return fmt.Errorf("the picture %s would take the place of %s", p.File, source)
			}
		}
	}
	return nil
}

func outside(what, path string) error {
	return fmt.Errorf("%s is %q, and has to be a path below this folder, with / between names", what, path)
}

// placed says in which line of the text an error of encoding/json is.
func placed(data []byte, err error) error {
	at := int64(-1)
	var syntax *json.SyntaxError
	var kind *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syntax):
		at = syntax.Offset
	case errors.As(err, &kind):
		at = kind.Offset
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		at = int64(len(data))
	}
	reason := strings.TrimPrefix(err.Error(), "json: ")
	if at < 0 {
		return errors.New(reason)
	}
	return fmt.Errorf("line %d: %s", 1+bytes.Count(data[:at], []byte("\n")), reason)
}
