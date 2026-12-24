package wiki_test

import (
	"strings"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/wiki/sanitizer"
)

func TestWholeDocumentPreservesNestedHeadingsAndRemovesUnsafeContent(t *testing.T) {
	c := sanitizer.NewCatalog()
	body := `<aside><div class="er-armor-set-infobox hidden" onclick="unsafe()"><table><tr><th><h4>Hood</h4></th></tr><tr><td>19.2</td></tr></table></div></aside><div class="tabber"><article class="tabber__panel" id="tabber-Heavy"><h3>Heavy</h3><script>unsafe</script></article></div>`
	html, err := c.Document(1, body, []string{"Set", "Hood", "Heavy"})
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{`class="er-armor-set-infobox"`, `<th><h4 id="p1-s2">Hood</h4></th>`, `data-tab="Heavy"`, `id="p1-s3"`, `<td>19.2</td>`} {
		if !strings.Contains(html, expected) {
			t.Fatal(expected, html)
		}
	}
	if strings.Contains(html, "unsafe") || strings.Contains(html, "hidden") {
		t.Fatal(html)
	}
	if _, err := c.Document(1, body, []string{"Set"}); err == nil {
		t.Fatal("accepted mismatched sections")
	}
}

func TestImageOnlyHeadingRetainsItsAnchorWithoutRedirectingPageLinks(t *testing.T) {
	c := sanitizer.NewCatalog()
	titles := []string{"Gallery", "", "Details"}
	c.Add(1, "Gallery", titles)
	body := `<h4><img src="https://static0.fextralifeimages.com/file/eldenring/portrait.png" onload="unsafe()"/></h4><h3>Details</h3><a href="/Gallery">Gallery</a>`
	result, err := c.Document(1, body, titles)
	if err != nil || !strings.Contains(result, `<h4 id="p1-s2"><img data-image=`) || !strings.Contains(result, `href="#p1-s1"`) || strings.Contains(result, "unsafe") {
		t.Fatal(result, err)
	}
	if _, err = c.Document(1, body, []string{"Gallery", "Unexpected", "Details"}); err == nil {
		t.Fatal("unexpected image consumed a text heading")
	}
}
