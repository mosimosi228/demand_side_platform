// Package bannerhtml проверяет фрагмент баннера и достаёт из него картинку, клик и пиксели.
// Пакет не ходит в сеть и не импортирует внутренние пакеты DSP, чтобы его можно было забрать в другой проект.
package bannerhtml

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// ErrInvalid — фрагмент не является баннером.
var ErrInvalid = errors.New("invalid banner")

// Banner — поля обычной картинки, снятые с фрагмента.
type Banner struct {
	ImageURL string
	ClickURL string
	MIME     string
	Alt      string
	Width    int
	Height   int
	Pixels   []string
}

// Parse читает фрагмент. Основная картинка — один img внутри единственной ссылки.
// Любой другой img остаётся только как пиксель 1×1.
func Parse(fragment string) (Banner, error) {
	return ParseWith(fragment, nil)
}

// ParseWith как Parse. Если у картинки нет расширения, lookup узнаёт MIME и файл не сохраняется.
func ParseWith(fragment string, lookup func(imageURL string) (string, error)) (Banner, error) {
	parsed, err := parseFragment(fragment, lookup)
	if err != nil {
		return Banner{}, err
	}
	return parsed.banner, nil
}

type tree struct {
	banner Banner
	anchor *html.Node
	nodes  []*html.Node
}

func parseFragment(fragment string, lookup func(string) (string, error)) (tree, error) {
	fragment = strings.TrimSpace(fragment)
	if fragment == "" {
		return tree{}, invalid("empty fragment")
	}
	ctx := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := html.ParseFragment(strings.NewReader(fragment), ctx)
	if err != nil {
		return tree{}, invalid(err.Error())
	}
	var anchors []*html.Node
	var images []*html.Node
	for _, node := range nodes {
		err = walk(node, func(el *html.Node) error {
			if forbidden[el.Data] {
				return invalid(el.Data + " is not allowed")
			}
			for _, attr := range el.Attr {
				name := strings.ToLower(attr.Key)
				if strings.HasPrefix(name, "on") {
					return invalid(name + " is not allowed")
				}
				if badScheme(attr.Val) {
					return invalid("scheme is not allowed")
				}
			}
			switch el.Data {
			case "a":
				anchors = append(anchors, el)
			case "img":
				images = append(images, el)
			}
			return nil
		})
		if err != nil {
			return tree{}, err
		}
	}
	if len(anchors) != 1 {
		return tree{}, invalid("banner needs one link")
	}
	anchor := anchors[0]
	href, ok := attr(anchor, "href")
	if !ok || !absoluteHTTP(href) {
		return tree{}, invalid("link href must be absolute http or https")
	}

	var main *html.Node
	var pixels []string
	seenPixel := map[string]struct{}{}
	for _, img := range images {
		width, widthOK := dimension(img, "width")
		height, heightOK := dimension(img, "height")
		if !widthOK || !heightOK {
			return tree{}, invalid("image needs width and height")
		}
		src, srcOK := attr(img, "src")
		if !srcOK || !absoluteHTTP(src) {
			return tree{}, invalid("image src must be absolute http or https")
		}
		if width == 1 && height == 1 {
			if _, dup := seenPixel[src]; dup {
				continue
			}
			seenPixel[src] = struct{}{}
			pixels = append(pixels, src)
			continue
		}
		if main != nil {
			return tree{}, invalid("second image is not a 1x1 pixel")
		}
		main = img
	}
	if main == nil || !descendant(main, anchor) {
		return tree{}, invalid("banner image must be inside the link")
	}
	width, _ := dimension(main, "width")
	height, _ := dimension(main, "height")
	if !iabSize(width, height) {
		return tree{}, invalid("banner size is not an IAB size")
	}
	src, _ := attr(main, "src")
	src = directImageURL(src)
	mime, err := mimeOf(src)
	if errors.Is(err, errNoExtension) && lookup != nil {
		mime, err = lookup(src)
		if err != nil || !knownMIME(mime) {
			return tree{}, invalid("image extension")
		}
	} else if errors.Is(err, errNoExtension) {
		return tree{}, invalid("image extension")
	} else if err != nil {
		return tree{}, err
	}
	banner := Banner{
		ImageURL: src,
		ClickURL: href,
		MIME:     mime,
		Width:    width,
		Height:   height,
		Pixels:   pixels,
	}
	if alt, ok := attr(main, "alt"); ok {
		banner.Alt = alt
	}
	return tree{banner: banner, anchor: anchor, nodes: nodes}, nil
}

func invalid(reason string) error {
	return fmt.Errorf("%w: %s", ErrInvalid, reason)
}

var forbidden = map[string]bool{
	"script": true,
	"iframe": true,
	"object": true,
	"embed":  true,
	"svg":    true,
}

func walk(node *html.Node, fn func(*html.Node) error) error {
	if node == nil {
		return nil
	}
	if node.Type == html.ElementNode {
		if err := fn(node); err != nil {
			return err
		}
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if err := walk(child, fn); err != nil {
			return err
		}
	}
	return nil
}

func descendant(node, ancestor *html.Node) bool {
	for parent := node.Parent; parent != nil; parent = parent.Parent {
		if parent == ancestor {
			return true
		}
	}
	return false
}

func attr(node *html.Node, key string) (string, bool) {
	for _, item := range node.Attr {
		if strings.EqualFold(item.Key, key) {
			return strings.TrimSpace(item.Val), true
		}
	}
	return "", false
}

func dimension(node *html.Node, key string) (int, bool) {
	raw, ok := attr(node, key)
	if !ok || raw == "" {
		return 0, false
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return 0, false
	}
	return value, true
}

func badScheme(value string) bool {
	scheme := strings.ToLower(strings.TrimSpace(value))
	return strings.HasPrefix(scheme, "javascript:") || strings.HasPrefix(scheme, "data:")
}

func absoluteHTTP(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}

// directImageURL достаёт файл картинки из обёртки Google Images: в пути /imgres расширения нет, оно лежит в imgurl.
func directImageURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	nested := strings.TrimSpace(parsed.Query().Get("imgurl"))
	if nested == "" || !absoluteHTTP(nested) {
		return raw
	}
	return nested
}

func mimeOf(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", invalid("image url")
	}
	switch strings.ToLower(path.Ext(parsed.Path)) {
	case ".jpg", ".jpeg":
		return "image/jpeg", nil
	case ".png":
		return "image/png", nil
	case ".gif":
		return "image/gif", nil
	case ".webp":
		return "image/webp", nil
	default:
		if path.Ext(parsed.Path) == "" {
			return "", errNoExtension
		}
		return "", invalid("image extension")
	}
}

var errNoExtension = errors.New("no image extension")

func knownMIME(mime string) bool {
	switch mime {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
		return true
	default:
		return false
	}
}

func iabSize(width, height int) bool {
	_, ok := iabSizes[[2]int{width, height}]
	return ok
}

// Размеры совпадают с IAB_BANNER_SIZES в web/src/catalog.ts.
var iabSizes = map[[2]int]struct{}{
	{300, 250}: {},
	{336, 280}: {},
	{728, 90}:  {},
	{970, 90}:  {},
	{970, 250}: {},
	{160, 600}: {},
	{120, 600}: {},
	{300, 600}: {},
	{320, 50}:  {},
	{320, 100}: {},
	{300, 50}:  {},
	{300, 100}: {},
	{468, 60}:  {},
	{250, 250}: {},
	{300, 500}: {},
	{900, 250}: {},
}
