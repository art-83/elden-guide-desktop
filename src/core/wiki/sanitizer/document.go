package sanitizer

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var presentation = regexp.MustCompile(`^er-[a-zA-Z0-9-]+$`)

func (c *Catalog) Document(id int, source string, titles []string) (string, error) {
	nodes, err := parse(source)
	if err != nil {
		return "", err
	}
	root := element("section")
	attr(root, "id", fmt.Sprintf("p%d-s1", id))
	index := 1
	var visit func(*html.Node, *html.Node)
	visit = func(n, parent *html.Node) {
		out := c.clean(n, id, false)
		if out == nil {
			return
		}
		if heading(n) {
			if !hasText(n) && (index >= len(titles) || strings.TrimSpace(titles[index]) != "" || !containsImage(n)) {
				return
			}
			index++
			if index <= len(titles) {
				attr(out, "id", fmt.Sprintf("p%d-s%d", id, index))
				if strings.TrimSpace(titles[index-1]) == "" {
					for child := n.FirstChild; child != nil; child = child.NextSibling {
						visit(child, out)
					}
				} else {
					out.AppendChild(textNode(titles[index-1]))
				}
				parent.AppendChild(out)
			}
			return
		}
		if n.Type == html.ElementNode {
			var classes []string
			for _, a := range n.Attr {
				if a.Key == "class" {
					for _, name := range strings.Fields(a.Val) {
						if presentation.MatchString(name) || name == "tabber__panel" || name == "tabber" {
							classes = append(classes, name)
						}
					}
				}
				if n.Data == "article" && a.Key == "id" && strings.HasPrefix(a.Val, "tabber-") {
					attr(out, "data-tab", strings.TrimPrefix(a.Val, "tabber-"))
				}
			}
			if len(classes) > 0 {
				attrs := out.Attr[:0]
				for _, a := range out.Attr {
					if a.Key != "class" {
						attrs = append(attrs, a)
					}
				}
				out.Attr = attrs
				attr(out, "class", strings.Join(classes, " "))
			}
		}
		parent.AppendChild(out)
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			visit(child, out)
		}
	}
	for _, n := range nodes {
		visit(n, root)
	}
	if index != len(titles) {
		return "", fmt.Errorf("unexpected number of headings for page %d", id)
	}
	var buffer bytes.Buffer
	err = html.Render(&buffer, root)
	return buffer.String(), err
}

func containsImage(node *html.Node) bool {
	if node.Type == html.ElementNode && node.Data == "img" {
		return true
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if containsImage(child) {
			return true
		}
	}
	return false
}
