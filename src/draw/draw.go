// Package draw turns code in color into its SVG.
package draw

import (
	"encoding/xml"
	"fmt"
	"strings"

	"github.com/whaaaley/timbre/src/colors"
	"github.com/whaaaley/timbre/src/letters"
)

// Every length but size is in the font's units, so each letter stands at a whole number.
const (
	size   = 14   // px, how high letters.Units are
	step   = 1500 // from one line to the next
	above  = 1110 // from the top of a line to where its letters stand
	edge   = 1150 // around the code
	corner = 570  // how round the corners are
	tab    = 4    // columns
)

// drawing collects the letters, each shape once and each color as one group, in the order they appear.
type drawing struct {
	shapes strings.Builder
	seen   map[rune]bool
	colors []string
	groups map[string]*strings.Builder
	wide   int
}

// SVG draws the code. Its letters are shapes, since a picture on a page can't load a font.
func SVG(title string, page colors.Page) (string, error) {
	d := drawing{seen: map[rune]bool{}, groups: map[string]*strings.Builder{}}
	for at, line := range page.Lines {
		if err := d.line(line, at*step); err != nil {
			return "", fmt.Errorf("line %d: %w", at+1, err)
		}
	}
	width, height := d.wide*letters.Wide+2*edge, len(page.Lines)*step+2*edge
	var svg strings.Builder
	fmt.Fprintf(&svg, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"%d %d %d %d\" role=\"img\">\n",
		pixels(width), pixels(height), -edge, -edge-above, width, height)
	fmt.Fprintf(&svg, "<title>%s</title>\n", escape(title))
	fmt.Fprintf(&svg, "<defs>\n%s</defs>\n", d.shapes.String())
	fmt.Fprintf(&svg, "<rect x=\"%d\" y=\"%d\" width=\"%d\" height=\"%d\" rx=\"%d\" fill=\"%s\"/>\n", -edge, -edge-above, width, height, corner, escape(page.Background))
	for _, color := range d.colors {
		fmt.Fprintf(&svg, "<g fill=\"%s\">\n%s</g>\n", escape(color), d.groups[color].String())
	}
	svg.WriteString("</svg>\n")
	return svg.String(), nil
}

func (d *drawing) line(pieces []colors.Piece, y int) error {
	column := 0
	for _, piece := range pieces {
		for _, letter := range piece.Text {
			switch letter {
			case '\t':
				column += tab - column%tab
				continue
			case ' ', '\u00a0':
				column++
				continue
			}
			if err := d.shape(letter); err != nil {
				return err
			}
			fmt.Fprintf(d.group(piece.Color), "<use href=\"#u%x\" x=\"%d\" y=\"%d\"/>\n", letter, column*letters.Wide, y)
			column++
			d.wide = max(d.wide, column)
		}
	}
	return nil
}

func (d *drawing) shape(letter rune) error {
	if d.seen[letter] {
		return nil
	}
	shape, err := letters.Shape(letter)
	if err != nil {
		return err
	}
	d.seen[letter] = true
	fmt.Fprintf(&d.shapes, "<path id=\"u%x\" d=\"%s\"/>\n", letter, shape)
	return nil
}

func (d *drawing) group(color string) *strings.Builder {
	if d.groups[color] == nil {
		d.groups[color] = &strings.Builder{}
		d.colors = append(d.colors, color)
	}
	return d.groups[color]
}

func pixels(units int) int { return (units*size + letters.Units/2) / letters.Units }

func escape(text string) string {
	var safe strings.Builder
	// A strings.Builder takes every write.
	_ = xml.EscapeText(&safe, []byte(text))
	return safe.String()
}
