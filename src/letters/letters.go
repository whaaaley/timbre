// Package letters gives the shape of each letter of JetBrains Mono.
package letters

import (
	_ "embed"
	"fmt"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Units is how many units a letter is high, and Wide how many each is wide.
const (
	Units = 1000
	Wide  = 600
)

//go:embed JetBrainsMono-Regular.ttf
var file []byte

var parsed = sync.OnceValues(func() (*sfnt.Font, error) { return sfnt.Parse(file) })

// Shape gives a letter's outline as an SVG path that stands on the line y = 0.
func Shape(letter rune) (string, error) {
	mono, err := parsed()
	if err != nil {
		return "", err
	}
	var buffer sfnt.Buffer
	at, err := mono.GlyphIndex(&buffer, letter)
	if err != nil {
		return "", err
	}
	size := fixed.I(Units)
	wide, err := mono.GlyphAdvance(&buffer, at, size, font.HintingNone)
	if err != nil {
		return "", err
	}
	if at == 0 || wide != fixed.I(Wide) {
		return "", fmt.Errorf("JetBrains Mono has no letter %q, %U", letter, letter)
	}
	outline, err := mono.LoadGlyph(&buffer, at, size, nil)
	if err != nil {
		return "", err
	}
	return path(outline), nil
}

func path(outline sfnt.Segments) string {
	var d strings.Builder
	for _, segment := range outline {
		switch segment.Op {
		case sfnt.SegmentOpMoveTo:
			if d.Len() > 0 {
				d.WriteString("Z")
			}
			write(&d, "M", segment.Args[:1])
		case sfnt.SegmentOpLineTo:
			write(&d, "L", segment.Args[:1])
		case sfnt.SegmentOpQuadTo:
			write(&d, "Q", segment.Args[:2])
		case sfnt.SegmentOpCubeTo:
			write(&d, "C", segment.Args[:3])
		}
	}
	if d.Len() > 0 {
		d.WriteString("Z")
	}
	return d.String()
}

func write(d *strings.Builder, sign string, points []fixed.Point26_6) {
	for _, point := range points {
		fmt.Fprintf(d, "%s%d %d", sign, point.X.Round(), point.Y.Round())
		sign = " "
	}
}
