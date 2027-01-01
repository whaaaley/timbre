package cli

import (
	"cmp"
	"errors"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/whaaaley/timbre/src/colors"
	drawing "github.com/whaaaley/timbre/src/draw"
	"github.com/whaaaley/timbre/src/pictures"
)

const (
	settings = "timbre.json"
	readme   = "README.md"
)

// drawn is one picture as its code draws it now.
type drawn struct{ file, svg string }

func draw() (string, *failure) {
	all, problem := every()
	if problem != nil {
		return "", problem
	}
	var said strings.Builder
	for _, one := range all {
		if err := pictures.WriteFile(one.file, one.svg); err != nil {
			return "", &failure{err.Error(), "make the picture's folder, or make it writable"}
		}
		said.WriteString("drew " + one.file + "\n")
	}
	page, now, problem := addressed(all)
	if problem != nil {
		return "", problem
	}
	if page != now {
		if err := pictures.WriteFile(readme, now); err != nil {
			return "", &failure{err.Error(), "make it writable"}
		}
		said.WriteString("gave the pictures in " + readme + " their new addresses\n")
	}
	return said.String(), nil
}

func check() (int, *failure) {
	all, problem := every()
	if problem != nil {
		return 2, problem
	}
	var old []string
	for _, one := range all {
		there, err := pictures.ReadFile(one.file)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return 2, &failure{err.Error(), "make the picture readable"}
		}
		// Git may check a picture out with the line ends of Windows.
		if strings.ReplaceAll(string(there), "\r\n", "\n") != one.svg {
			old = append(old, one.file+" is not what its code draws")
		}
	}
	page, now, problem := addressed(all)
	if problem != nil {
		return 2, problem
	}
	if page != now {
		old = append(old, readme+" shows a picture by an old address")
	}
	if old != nil {
		return 1, &failure{strings.Join(old, "\ntimbre: "), "run timbre draw"}
	}
	return 0, nil
}

// addressed gives the README as it is, and with the newest address of each picture. A README that isn't there stays so.
func addressed(all []drawn) (page, now string, problem *failure) {
	text, err := pictures.ReadFile(readme)
	if errors.Is(err, fs.ErrNotExist) || pictures.Link(readme) != "" {
		return "", "", nil
	}
	if err != nil {
		return "", "", &failure{err.Error(), "make the file readable"}
	}
	page, now = string(text), string(text)
	for _, one := range all {
		now = pictures.Address(now, one.file, one.svg)
	}
	return page, now, nil
}

// every draws all pictures before one is written, so that a failure leaves the folder as it was.
func every() ([]drawn, *failure) {
	text, err := pictures.ReadFile(settings)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, &failure{"this folder has no " + settings, "go to the project's root, or write one as docs/reference.md shows"}
	}
	if err != nil {
		return nil, &failure{err.Error(), "make the file readable"}
	}
	file, err := pictures.Parse(text)
	if err != nil {
		return nil, &failure{settings + ": " + err.Error(), "correct it as docs/reference.md shows"}
	}
	for _, path := range file.Paths() {
		if link := pictures.Link(path); link != "" {
			return nil, &failure{link + " is a link, and " + settings + " names the files of this project alone", "name the file itself"}
		}
	}
	own, problem := brought(file)
	if problem != nil {
		return nil, problem
	}
	painter, err := colors.New(file.Theme, own, cache())
	if err != nil {
		return nil, &failure{err.Error(), "name a theme of Shiki's, or correct the project's own file"}
	}
	defer painter.Close()
	var all []drawn
	for _, picture := range file.Pictures {
		svg, problem := one(painter, picture, file.Background)
		if problem != nil {
			return nil, problem
		}
		all = append(all, drawn{picture.File, svg})
	}
	return all, nil
}

// brought reads the project's own grammars and theme.
func brought(file pictures.File) (colors.Own, *failure) {
	own := colors.Own{Grammars: map[string][]byte{}}
	for _, name := range slices.Sorted(maps.Keys(file.Grammars)) {
		data, err := pictures.ReadFile(file.Grammars[name])
		if err != nil {
			return own, &failure{err.Error(), "correct the path of " + name + " in " + settings}
		}
		own.Grammars[name] = data
	}
	if !file.OwnTheme() {
		return own, nil
	}
	data, err := pictures.ReadFile(file.Theme)
	if err != nil {
		return own, &failure{err.Error(), "correct the path of theme in " + settings}
	}
	own.Theme = data
	return own, nil
}

func one(painter *colors.Painter, picture pictures.Picture, background string) (string, *failure) {
	text, err := pictures.ReadFile(picture.Code)
	if err != nil {
		return "", &failure{err.Error(), "correct the path of code in " + settings}
	}
	code, err := picture.Source(string(text))
	if err != nil {
		return "", &failure{err.Error(), "correct code, language or block in " + settings}
	}
	page, err := painter.Paint(code, picture.Language)
	if err != nil {
		return "", &failure{picture.File + ": " + err.Error(), "name a language of Shiki's, or correct its grammar under grammars in " + settings}
	}
	page.Background = cmp.Or(background, page.Background)
	svg, err := drawing.SVG(picture.Title, page)
	if err != nil {
		return "", &failure{picture.File + ": " + err.Error(), "take that letter out of the code"}
	}
	return svg, nil
}
