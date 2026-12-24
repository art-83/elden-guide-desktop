package sanitizer

import (
	"fmt"
	"io"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var (
	sectionID   = regexp.MustCompile(`^p[0-9]+-s[0-9]+$`)
	sectionLink = regexp.MustCompile(`^#p[0-9]+-s[0-9]+$`)
	number      = regexp.MustCompile(`^[0-9]{1,4}$`)
)

func verified(a html.Attribute) bool {
	switch a.Key {
	case "alt", "scope":
		return true
	case "id":
		return sectionID.MatchString(a.Val)
	case "href":
		return sectionLink.MatchString(a.Val)
	case "rowspan", "colspan":
		return number.MatchString(a.Val)
	case "data-image":
		return assetName.MatchString(a.Val) || strings.HasPrefix(a.Val, "https://static0.fextralifeimages.com/file/eldenring/")
	case "class":
		for _, name := range strings.Fields(a.Val) {
			if !layout.MatchString(name) {
				return false
			}
		}
		return true
	}
	return false
}

// Verify accepts only the markup this package can produce. Use it for HTML that was
// sanitized elsewhere, because the interface displays stored sections as they are.
func Verify(markup string) error {
	tokens := html.NewTokenizer(strings.NewReader(markup))
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			if err := tokens.Err(); err != io.EOF {
				return err
			}
			return nil
		case html.TextToken:
		case html.StartTagToken, html.SelfClosingTagToken, html.EndTagToken:
			token := tokens.Token()
			if !contains(allow, token.Data) {
				return fmt.Errorf("unexpected element %q", token.Data)
			}
			for _, a := range token.Attr {
				if !verified(a) {
					return fmt.Errorf("unexpected attribute %q", a.Key)
				}
			}
		default:
			return fmt.Errorf("unexpected markup")
		}
	}
}
