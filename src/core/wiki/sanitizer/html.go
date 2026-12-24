package sanitizer

import (
	"bytes"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type Catalog struct {
	pages   map[string]int
	anchors map[int]map[string]string
}

func NewCatalog() *Catalog { return &Catalog{map[string]int{}, map[int]map[string]string{}} }
func key(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(s, "_", " ")), " "))
}
func (c *Catalog) Add(id int, name string, sections []string, aliases ...string) {
	for _, name := range append(aliases, name) {
		c.pages[key(name)] = id
	}
	c.anchors[id] = map[string]string{}
	for i, title := range sections {
		anchor := fmt.Sprintf("p%d-s%d", id, i+1)
		c.anchors[id][anchor] = anchor
		if label := key(title); label != "" {
			c.anchors[id][label] = anchor
		}
	}
}
func (c *Catalog) href(page int, raw string, local bool) string {
	if local {
		var id int
		if _, err := fmt.Sscanf(raw, "#p%d-s", &id); err == nil && len(raw) > 1 && c.anchors[id][raw[1:]] == raw[1:] {
			return raw
		}
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || raw == "" || u.User != nil || u.Scheme != "" && u.Scheme != "https" && u.Scheme != "http" {
		return ""
	}
	if u.Host != "" && u.Host != "eldenring.wiki.fextralife.com" {
		return ""
	}
	id := page
	if u.Path != "" {
		name := strings.TrimPrefix(u.Path, "/")
		if name == "index.php" {
			name = u.Query().Get("title")
		}
		id = c.pages[key(name)]
	}
	if c.anchors[id] == nil {
		return ""
	}
	if target := c.anchors[id][key(u.Fragment)]; target != "" {
		return "#" + target
	}
	return fmt.Sprintf("#p%d-s1", id)
}

var allow = strings.Fields("div article section aside p h1 h2 h3 h4 h5 h6 span a img strong em b i u s del sup sub small br hr blockquote pre code kbd ul ol li dl dt dd table caption thead tbody tfoot tr th td colgroup col figure figcaption details summary")
var reject = strings.Fields("script style iframe object embed template svg math noscript form input button textarea select link meta base nav canvas video audio applet frame frameset")
var layout = regexp.MustCompile(`^er-(weapon|stat|attribute|general|passive)-[a-z-]+$`)

func attr(n *html.Node, k, v string) { n.Attr = append(n.Attr, html.Attribute{Key: k, Val: v}) }
func element(tag string) *html.Node {
	return &html.Node{Type: html.ElementNode, Data: tag, DataAtom: atom.Lookup([]byte(tag))}
}
func textNode(s string) *html.Node { return &html.Node{Type: html.TextNode, Data: s} }

func (c *Catalog) clean(n *html.Node, id int, local bool) *html.Node {
	if n.Type == html.TextNode {
		return textNode(n.Data)
	}
	if n.Type != html.ElementNode || n.Namespace != "" || contains(reject, n.Data) {
		return nil
	}
	tag := n.Data
	if !contains(allow, tag) {
		tag = "span"
	}
	out := element(tag)
	for _, a := range n.Attr {
		if a.Namespace != "" {
			continue
		}
		switch a.Key {
		case "rowspan", "colspan":
			if tag == "th" || tag == "td" {
				if v, err := strconv.Atoi(a.Val); err == nil && v > 0 && v <= 1000 {
					attr(out, a.Key, strconv.Itoa(v))
				}
			}
		case "scope":
			if tag == "th" && contains([]string{"row", "col", "rowgroup", "colgroup"}, a.Val) {
				attr(out, a.Key, a.Val)
			}
		case "href":
			if tag == "a" {
				if href := c.href(id, a.Val, local); href != "" {
					attr(out, "href", href)
				}
			}
		case "class":
			var classes []string
			for _, name := range strings.Fields(a.Val) {
				if layout.MatchString(name) {
					classes = append(classes, name)
				}
			}
			if len(classes) > 0 {
				attr(out, "class", strings.Join(classes, " "))
			}
		case "alt":
			if tag == "img" {
				attr(out, "alt", a.Val)
			}
		case "src":
			if tag == "img" {
				u, err := url.Parse(a.Val)
				if err == nil && u.Scheme == "https" && u.Host == "static0.fextralifeimages.com" && u.User == nil && strings.HasPrefix(u.Path, "/file/eldenring/") && contains([]string{".png", ".jpg", ".jpeg", ".webp"}, strings.ToLower(path.Ext(u.Path))) {
					u.RawQuery = ""
					u.Fragment = ""
					attr(out, "data-image", u.String())
				}
			}
		}
	}
	return out
}

func contains(names []string, s string) bool {
	for _, v := range names {
		if v == s {
			return true
		}
	}
	return false
}

func parse(s string) ([]*html.Node, error) {
	return html.ParseFragment(strings.NewReader(s), element("div"))
}
func heading(n *html.Node) bool {
	return n.Type == html.ElementNode && len(n.Data) == 2 && n.Data[0] == 'h' && n.Data[1] >= '1' && n.Data[1] <= '6'
}

func (c *Catalog) Native(id int, body string) ([]*html.Node, error) {
	nodes, err := parse(body)
	if err != nil {
		return nil, err
	}
	roots := []*html.Node{element("section")}
	var visit func(*html.Node, *html.Node)
	visit = func(n, parent *html.Node) {
		cleaned := c.clean(n, id, false)
		if cleaned == nil {
			return
		}
		if heading(n) {
			if !hasText(n) {
				return
			}
			roots = append(roots, element("section"))
			return
		}
		parent.AppendChild(cleaned)
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			before := len(roots)
			visit(child, cleaned)
			if before != len(roots) {
				cleaned = roots[len(roots)-1]
			}
		}
	}
	for _, n := range nodes {
		visit(n, roots[len(roots)-1])
	}
	return roots, nil
}

func (c *Catalog) Local(id int, source string) ([]*html.Node, error) {
	nodes, err := parse(source)
	if err != nil {
		return nil, err
	}
	var roots []*html.Node
	var visit func(*html.Node, *html.Node) error
	visit = func(n, parent *html.Node) error {
		out := c.clean(n, id, true)
		if out == nil {
			return nil
		}
		for _, a := range n.Attr {
			if n.Data == "a" && a.Key == "href" && c.href(id, a.Val, true) == "" {
				return fmt.Errorf("invalid local reference %q", a.Val)
			}
		}
		parent.AppendChild(out)
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			if err := visit(child, out); err != nil {
				return err
			}
		}
		return nil
	}
	for _, n := range nodes {
		if n.Type == html.TextNode && strings.TrimSpace(n.Data) == "" {
			continue
		}
		want := fmt.Sprintf("p%d-s%d", id, len(roots)+1)
		if n.Data != "section" || len(n.Attr) != 1 || n.Attr[0].Key != "id" || n.Attr[0].Val != want || n.FirstChild == nil || !heading(n.FirstChild) {
			return nil, fmt.Errorf("expected section %s", want)
		}
		root := element("section")
		for child := n.FirstChild.NextSibling; child != nil; child = child.NextSibling {
			if err := visit(child, root); err != nil {
				return nil, err
			}
		}
		roots = append(roots, root)
	}
	return roots, nil
}

func Render(root *html.Node, section, title string, level int) (string, string, error) {
	var plain strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			if s := strings.Join(strings.Fields(n.Data), " "); s != "" {
				plain.WriteString(s)
				plain.WriteByte(' ')
			}
			return
		}
		if n.Data == "tr" {
			plain.WriteString("\n| ")
			for child := n.FirstChild; child != nil; child = child.NextSibling {
				if child.Data == "td" || child.Data == "th" {
					plain.WriteString(strings.Join(strings.Fields(cellText(child)), " "))
					plain.WriteString(" | ")
				}
			}
			plain.WriteByte('\n')
			return
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
		switch n.Data {
		case "p", "li", "tr", "div", "br", "blockquote", "dd", "dt", "pre":
			plain.WriteByte('\n')
		}
	}
	walk(root)
	h := element(fmt.Sprintf("h%d", min(6, max(1, level))))
	h.AppendChild(textNode(title))
	root.InsertBefore(h, root.FirstChild)
	attr(root, "id", section)
	var htmlText bytes.Buffer
	if err := html.Render(&htmlText, root); err != nil {
		return "", "", err
	}
	var lines []string
	for _, v := range strings.Split(plain.String(), "\n") {
		if s := strings.TrimSpace(v); s != "" {
			lines = append(lines, s)
		}
	}
	return htmlText.String(), strings.Join(lines, "\n"), nil
}

func hasText(n *html.Node) bool {
	if n.Type == html.TextNode {
		return strings.TrimSpace(n.Data) != ""
	}
	for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
		if hasText(ch) {
			return true
		}
	}
	return false
}

func cellText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(cellText(c))
	}
	return strings.TrimSpace(b.String())
}
