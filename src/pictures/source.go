package pictures

import (
	"fmt"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

func (p Picture) markdown() bool { return strings.HasSuffix(strings.ToLower(p.Code), ".md") }

// Source gives the code of a picture from its file's content, without the empty lines around it.
func (p Picture) Source(content string) (string, error) {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	if p.markdown() {
		found := blocks([]byte(content), p.Language)
		if len(found) < p.Block {
			return "", fmt.Errorf("%s has %d code blocks in %s, and block %d is asked for", p.Code, len(found), p.Language, p.Block)
		}
		content = found[p.Block-1]
	}
	lines := strings.Split(content, "\n")
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		return "", fmt.Errorf("%s has no code to draw", p.Code)
	}
	return strings.Join(lines, "\n"), nil
}

// blocks gives the code of each fenced block in the language, in the order a page shows them.
func blocks(markdown []byte, language string) []string {
	var found []string
	var look func(node ast.Node)
	look = func(node ast.Node) {
		if block, ok := node.(*ast.FencedCodeBlock); ok && string(block.Language(markdown)) == language {
			var code strings.Builder
			for at := range block.Lines().Len() {
				line := block.Lines().At(at)
				code.Write(line.Value(markdown))
			}
			found = append(found, code.String())
		}
		for child := node.FirstChild(); child != nil; child = child.NextSibling() {
			look(child)
		}
	}
	look(goldmark.DefaultParser().Parse(text.NewReader(markdown)))
	return found
}
