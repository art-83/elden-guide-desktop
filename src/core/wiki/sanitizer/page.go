package sanitizer

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// LocalImage marks an image that was copied to the wiki assets under this name.
const LocalImage = "data-local-image"

var assetName = regexp.MustCompile(`^[0-9a-f]{64}\.(?:png|jpe?g|webp|gif)$`)

// Section is a sanitized part of a page that starts at a heading.
type Section struct {
	Title string
	Level int
	ID    string
	Root  *html.Node
}

// Page splits a document at its headings. The first section has no title when
// content comes before the first heading. Links must already point to sections.
func (c *Catalog) Page(id int, nodes []*html.Node) []Section {
	sections := []Section{{Level: 1, Root: element("section")}}
	var visit func(n, parent *html.Node, table bool)
	visit = func(n, parent *html.Node, table bool) {
		out := c.clean(n, id, true)
		if out == nil {
			return
		}
		if heading(n) && !table {
			if hasText(n) {
				sections = append(sections, Section{
					Title: strings.Join(strings.Fields(cellText(n)), " "),
					Level: int(n.Data[1] - '0'), ID: attribute(n, "id"), Root: element("section"),
				})
			}
			return
		}
		if n.Data == "img" {
			if name := attribute(n, LocalImage); assetName.MatchString(name) {
				attr(out, "data-image", name)
			}
		}
		parent.AppendChild(out)
		table = table || n.Data == "table"
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			before := len(sections)
			visit(child, out, table)
			if before != len(sections) {
				out = sections[len(sections)-1].Root
			}
		}
	}
	for _, n := range nodes {
		visit(n, sections[len(sections)-1].Root, false)
	}
	if first := sections[0].Root; len(sections) > 1 && !hasText(first) && !containsImage(first) {
		return sections[1:]
	}
	return sections
}

func attribute(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == key {
			return a.Val
		}
	}
	return ""
}
