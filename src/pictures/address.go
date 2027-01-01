package pictures

import (
	"crypto/sha256"
	"fmt"
	"regexp"
)

// Address puts a picture's own mark behind each address of it in a page that ends in ?v=.
// A page such as GitHub's keeps a picture for some minutes, and a changed one is new to it only by another address.
func Address(page, file, svg string) string {
	mark := fmt.Sprintf("%x", sha256.Sum256([]byte(svg)))[:8]
	address := regexp.MustCompile(`(^|[^\w./-]|[^\w./-]\./)` + regexp.QuoteMeta(file) + `\?v=\w*`)
	return address.ReplaceAllString(page, "${1}"+file+"?v="+mark)
}
