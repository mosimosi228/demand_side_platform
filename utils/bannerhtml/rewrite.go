package bannerhtml

import (
	"strings"

	"golang.org/x/net/html"
)

// Rewrite подменяет клик у ссылки и дописывает пиксели показа.
// Уже найденные пиксели 1×1 остаются. Пустой click оставляет исходный href.
// Этот DSP на ставке Rewrite не вызывает: ставка собирается из полей картинки.
func Rewrite(fragment, click string, pixels []string) (string, error) {
	parsed, err := parseFragment(fragment, nil)
	if err != nil {
		return "", err
	}
	click = strings.TrimSpace(click)
	if click != "" {
		if !absoluteHTTP(click) {
			return "", invalid("click must be absolute http or https")
		}
		setAttr(parsed.anchor, "href", click)
	}

	seen := map[string]struct{}{}
	for _, pixel := range parsed.banner.Pixels {
		seen[pixel] = struct{}{}
	}
	extra := make([]*html.Node, 0, len(pixels))
	for _, pixel := range pixels {
		pixel = strings.TrimSpace(pixel)
		if pixel == "" {
			continue
		}
		if _, dup := seen[pixel]; dup {
			continue
		}
		if !absoluteHTTP(pixel) {
			return "", invalid("pixel must be absolute http or https")
		}
		seen[pixel] = struct{}{}
		extra = append(extra, pixelNode(pixel))
	}

	var buf strings.Builder
	for _, node := range parsed.nodes {
		if err := html.Render(&buf, node); err != nil {
			return "", err
		}
	}
	for _, node := range extra {
		if err := html.Render(&buf, node); err != nil {
			return "", err
		}
	}
	return buf.String(), nil
}

func setAttr(node *html.Node, key, value string) {
	for i, item := range node.Attr {
		if strings.EqualFold(item.Key, key) {
			node.Attr[i].Val = value
			return
		}
	}
	node.Attr = append(node.Attr, html.Attribute{Key: key, Val: value})
}

func pixelNode(src string) *html.Node {
	return &html.Node{
		Type: html.ElementNode,
		Data: "img",
		Attr: []html.Attribute{
			{Key: "src", Val: src},
			{Key: "width", Val: "1"},
			{Key: "height", Val: "1"},
			{Key: "alt", Val: ""},
		},
	}
}
