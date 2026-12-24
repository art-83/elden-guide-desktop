package tree

import (
	"bytes"
	"fmt"
	stdhtml "html"
	"path"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"golang.org/x/net/html"
)

var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithParserOptions(parser.WithAutoHeadingID()))

// document is one parsed file. An explicit title from Markdown metadata wins over headings.
type document struct {
	nodes            []*html.Node
	title, metaTitle string
	aliases          []string
}

func parse(name, text string) (document, error) {
	var d document
	switch strings.ToLower(path.Ext(name)) {
	case ".md", ".markdown":
		var out bytes.Buffer
		text = d.frontMatter(text)
		if err := markdown.Convert([]byte(text), &out); err != nil {
			return d, fmt.Errorf("read %s: %w", name, err)
		}
		text = out.String()
	case ".txt":
		var out strings.Builder
		for _, part := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n") {
			if part = strings.TrimSpace(part); part != "" {
				out.WriteString("<p>" + strings.ReplaceAll(stdhtml.EscapeString(part), "\n", "<br>") + "</p>")
			}
		}
		text = out.String()
	}
	root, err := html.Parse(strings.NewReader(text))
	if err != nil {
		return d, fmt.Errorf("read %s: %w", name, err)
	}
	var body, main *html.Node
	for n := range root.Descendants() {
		if n.Type != html.ElementNode || n.Namespace != "" {
			continue
		}
		switch n.Data {
		case "title":
			if d.title == "" && n.FirstChild != nil {
				d.title = strings.Join(strings.Fields(n.FirstChild.Data), " ")
			}
		case "meta":
			var key, value string
			for _, a := range n.Attr {
				switch a.Key {
				case "name":
					key = a.Val
				case "content":
					value = a.Val
				}
			}
			if strings.EqualFold(key, "aliases") {
				d.alias(strings.Split(value, ",")...)
			}
		case "body":
			body = n
		case "main":
			if main == nil {
				main = n
			}
		}
	}
	if main != nil {
		body = main
	}
	if body != nil {
		for n := range body.ChildNodes() {
			d.nodes = append(d.nodes, n)
		}
	}
	return d, nil
}

// alias adds other names of the page.
func (d *document) alias(names ...string) {
	for _, name := range names {
		if name = strings.Trim(strings.TrimSpace(name), `"'`); name != "" {
			d.aliases = append(d.aliases, name)
		}
	}
}

// frontMatter removes the metadata block before the text and reads its title and aliases.
func (d *document) frontMatter(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return text
	}
	block, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return text
	}
	list := false
	for line := range strings.Lines(block) {
		if item, ok := strings.CutPrefix(strings.TrimSpace(line), "- "); ok {
			if list {
				d.alias(item)
			}
			continue
		}
		key, value, _ := strings.Cut(line, ":")
		value = strings.TrimSpace(value)
		list = key == "aliases"
		switch {
		case key == "title":
			d.metaTitle = strings.Trim(value, `"'`)
		case list:
			d.alias(strings.Split(strings.Trim(value, "[]"), ",")...)
		}
	}
	return body
}
