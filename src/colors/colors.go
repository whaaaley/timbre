// Package colors tells which color a theme gives each part of some code.
package colors

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/frostybee/nuri"
	"github.com/frostybee/nuri/bundle/full"
)

// Piece is some text in one color, such as #61afef.
type Piece struct{ Text, Color string }

// Page is code in color, line by line, and the color behind it.
type Page struct {
	Background string
	Lines      [][]Piece
}

// Own is what the project brings: grammars by the name of their language, and a theme where it has its own.
type Own struct {
	Grammars map[string][]byte
	Theme    []byte
}

// ours stands before the name of a project's own grammar, since Shiki reads some names, such as js, as another.
const ours = "the project's "

// Painter holds one theme and every grammar.
type Painter struct {
	shiki *nuri.Highlighter
	theme string
	own   map[string][]byte
}

// New makes a painter for a theme, by the name of one of Shiki's or the path of the project's own.
// Making the engine takes longer than all the rest, so it is kept in the cache folder where one is named.
func New(theme string, own Own, cache string) (*Painter, error) {
	// A time limit would make a picture depend on how busy the computer is.
	options := []nuri.Option{nuri.WithFS(full.FS()), nuri.WithPoolSize(1), nuri.WithTimeoutMs(0), nuri.WithMinContrast(0), nuri.WithRegexInterruption(false)}
	if cache != "" {
		options = append(options, nuri.WithCompilationCacheDir(cache))
	}
	for _, name := range slices.Sorted(maps.Keys(own.Grammars)) {
		if err := holds(own.Grammars[name], "scopeName"); err != nil {
			return nil, fmt.Errorf("the grammar of %s %w", name, err)
		}
		options = append(options, nuri.WithGrammar(ours+name, own.Grammars[name]))
	}
	if own.Theme != nil {
		if err := holds(own.Theme, "tokenColors", "settings", "colors"); err != nil {
			return nil, fmt.Errorf("the theme %s %w", theme, err)
		}
		options = append(options, nuri.WithTheme(theme, own.Theme))
	}
	shiki, err := nuri.New(context.Background(), options...)
	if err != nil {
		return nil, fmt.Errorf("a grammar or the theme can't be used: %w", err)
	}
	painter := &Painter{shiki, theme, own.Grammars}
	_, err = shiki.GetThemeColors(theme)
	if errors.Is(err, nuri.ErrThemeNotFound) {
		painter.Close()
		return nil, fmt.Errorf("no theme is called %q", theme)
	}
	if err != nil {
		painter.Close()
		return nil, fmt.Errorf("the theme %s can't be used: %w", theme, err)
	}
	return painter, nil
}

// holds says what is wrong with a JSON file that has none of the keys it needs.
func holds(data []byte, keys ...string) error {
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return fmt.Errorf("is no JSON object: %w", err)
	}
	for _, key := range keys {
		if _, ok := all[key]; ok {
			return nil
		}
	}
	return fmt.Errorf("has no %s", keys[0])
}

// Close frees what the painter holds. What fails then is lost with the program anyway.
func (p *Painter) Close() { _ = p.shiki.Close(context.Background()) }

// Paint colors some code.
func (p *Painter) Paint(code, language string) (Page, error) {
	name := language
	if _, ok := p.own[language]; ok {
		name = ours + language
	}
	got, err := p.shiki.CodeToTokens(context.Background(), code, nuri.CodeToTokensOptions{Lang: name, Theme: p.theme})
	if err != nil {
		return Page{}, fmt.Errorf("the grammar of %s can't be used: %w", language, err)
	}
	if len(got.Diagnostics) > 0 {
		return Page{}, fmt.Errorf("line %d can't be read with the grammar of %s: %s", got.Diagnostics[0].Line, language, got.Diagnostics[0].Kind)
	}
	page := Page{Background: got.BG}
	known := false
	for _, tokens := range got.Tokens {
		var line []Piece
		for _, token := range tokens {
			known = known || len(token.Scopes) > 0
			color := token.Color
			if color == "" {
				color = got.FG
			}
			line = append(line, Piece{token.Content, color})
		}
		page.Lines = append(page.Lines, line)
	}
	// Shiki gives a language it doesn't know back in one color, without a word.
	if !known {
		return Page{}, fmt.Errorf("no grammar is called %q", language)
	}
	return page, nil
}
