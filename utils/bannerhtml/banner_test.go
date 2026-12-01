package bannerhtml

import (
	"errors"
	"strings"
	"testing"
)

const validBanner = `<a href="https://track.example/click"><img src="https://cdn.example/banner.jpg?x=1" width="300" height="250" alt="Offer"></a><img src="https://px.example/show" width="1" height="1">`

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		html    string
		image   string
		click   string
		mime    string
		alt     string
		width   int
		height  int
		pixels  []string
		invalid bool
	}{
		{
			name:   "banner and pixel",
			html:   validBanner,
			image:  "https://cdn.example/banner.jpg?x=1",
			click:  "https://track.example/click",
			mime:   "image/jpeg",
			alt:    "Offer",
			width:  300,
			height: 250,
			pixels: []string{"https://px.example/show"},
		},
		{
			name:   "jpeg extension",
			html:   `<a href="https://track.example/click"><img src="https://cdn.example/banner.jpeg" width="728" height="90"></a>`,
			image:  "https://cdn.example/banner.jpeg",
			click:  "https://track.example/click",
			mime:   "image/jpeg",
			width:  728,
			height: 90,
		},
		{
			name:   "png gif webp",
			html:   `<a href="http://track.example/click"><img src="http://cdn.example/banner.PNG" width="320" height="50"></a>`,
			image:  "http://cdn.example/banner.PNG",
			click:  "http://track.example/click",
			mime:   "image/png",
			width:  320,
			height: 50,
		},
		{
			name:   "pixel without extension",
			html:   `<a href="https://track.example/click"><img src="https://cdn.example/banner.jpg?x=1" width="300" height="250" alt="Offer"></a><img src="https://px.example/pixel" width="1" height="1">`,
			image:  "https://cdn.example/banner.jpg?x=1",
			click:  "https://track.example/click",
			mime:   "image/jpeg",
			alt:    "Offer",
			width:  300,
			height: 250,
			pixels: []string{"https://px.example/pixel"},
		},
		{name: "pixel inside the link", html: `<a href="https://track.example/click"><img src="https://cdn.example/a.jpg" width="300" height="250"><img src="https://px.example/in" width="1" height="1"></a>`, image: "https://cdn.example/a.jpg", click: "https://track.example/click", mime: "image/jpeg", width: 300, height: 250, pixels: []string{"https://px.example/in"}},
		{name: "only pixel", html: `<a href="https://track.example/click"><img src="https://px.example/in" width="1" height="1"></a>`, invalid: true},
		{name: "second banner", html: `<a href="https://track.example/click"><img src="https://cdn.example/a.jpg" width="300" height="250"></a><img src="https://cdn.example/b.jpg" width="300" height="250">`, invalid: true},
		{name: "missing size", html: `<a href="https://track.example/click"><img src="https://cdn.example/a.jpg"></a>`, invalid: true},
		{name: "script", html: `<a href="https://track.example/click"><img src="https://cdn.example/a.jpg" width="300" height="250"></a><script>alert(1)</script>`, invalid: true},
		{name: "iframe", html: `<a href="https://track.example/click"><img src="https://cdn.example/a.jpg" width="300" height="250"></a><iframe src="https://evil.example"></iframe>`, invalid: true},
		{name: "onclick", html: `<a href="https://track.example/click" onclick="steal()"><img src="https://cdn.example/a.jpg" width="300" height="250"></a>`, invalid: true},
		{name: "relative src", html: `<a href="https://track.example/click"><img src="/banner.jpg" width="300" height="250"></a>`, invalid: true},
		{name: "data src", html: `<a href="https://track.example/click"><img src="data:image/gif;base64,AAAA" width="300" height="250"></a>`, invalid: true},
		{name: "not iab", html: `<a href="https://track.example/click"><img src="https://cdn.example/a.jpg" width="100" height="100"></a>`, invalid: true},
		{name: "no extension", html: `<a href="https://track.example/click"><img src="https://cdn.example/banner" width="300" height="250"></a>`, invalid: true},
		{
			name:   "google imgres",
			html:   `<a href="https://track.example/click"><img src="https://www.google.com/imgres?q=img%20300x250&amp;imgurl=https%3A%2F%2Fwww.bonafidemag.com%2Fwp-content%2Fuploads%2F2020%2F12%2F300x250.jpg&amp;w=300&amp;h=250" width="300" height="250"></a>`,
			image:  "https://www.bonafidemag.com/wp-content/uploads/2020/12/300x250.jpg",
			click:  "https://track.example/click",
			mime:   "image/jpeg",
			width:  300,
			height: 250,
		},
		{name: "bad href", html: `<a href="javascript:alert(1)"><img src="https://cdn.example/a.jpg" width="300" height="250"></a>`, invalid: true},
		{name: "gif", html: `<a href="https://track.example/click"><img src="https://cdn.example/a.gif" width="468" height="60"></a>`, image: "https://cdn.example/a.gif", click: "https://track.example/click", mime: "image/gif", width: 468, height: 60},
		{name: "webp", html: `<a href="https://track.example/click"><img src="https://cdn.example/a.webp" width="250" height="250"></a>`, image: "https://cdn.example/a.webp", click: "https://track.example/click", mime: "image/webp", width: 250, height: 250},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Parse(test.html)
			if test.invalid {
				if !errors.Is(err, ErrInvalid) {
					t.Fatalf("err %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.ImageURL != test.image || got.ClickURL != test.click || got.MIME != test.mime || got.Alt != test.alt || got.Width != test.width || got.Height != test.height {
				t.Fatalf("%#v", got)
			}
			if strings.Join(got.Pixels, ",") != strings.Join(test.pixels, ",") {
				t.Fatalf("pixels %#v", got.Pixels)
			}
		})
	}
}

func TestParseImageWithoutExtension(t *testing.T) {
	html := `<a href="https://google.com"><img src="https://www.google.com/imgres?q=img%20300x250&amp;imgurl=https%3A%2F%2Fwww.lets.havelook.at%2Fmedrect&amp;w=300&amp;h=250" width="300" height="100" alt="ыфвфы"></a>`
	if _, err := Parse(html); !errors.Is(err, ErrInvalid) {
		t.Fatalf("without lookup %v", err)
	}
	got, err := ParseWith(html, func(imageURL string) (string, error) {
		if imageURL != "https://www.lets.havelook.at/medrect" {
			t.Fatalf("url %s", imageURL)
		}
		return "image/jpeg", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.ImageURL != "https://www.lets.havelook.at/medrect" || got.MIME != "image/jpeg" || got.Width != 300 || got.Height != 100 || got.Alt != "ыфвфы" || got.ClickURL != "https://google.com" {
		t.Fatalf("%#v", got)
	}
}

func TestRewrite(t *testing.T) {
	got, err := Rewrite(validBanner, "https://dsp.example/click", []string{"https://px.example/show", "https://px.example/next"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `href="https://dsp.example/click"`) {
		t.Fatalf("href %s", got)
	}
	if strings.Contains(got, `href="https://track.example/click"`) {
		t.Fatalf("old click %s", got)
	}
	if strings.Count(got, "https://px.example/show") != 1 {
		t.Fatalf("pixel once %s", got)
	}
	if !strings.Contains(got, "https://px.example/next") {
		t.Fatalf("new pixel %s", got)
	}

	kept, err := Rewrite(validBanner, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(kept, `href="https://track.example/click"`) {
		t.Fatalf("kept href %s", kept)
	}

	rewritten, err := Rewrite(`<a href="https://track.example/click"><img src="https://cdn.example/a.jpg" width="300" height="250"></a><script>alert(1)</script>`, "https://dsp.example/click", nil)
	if !errors.Is(err, ErrInvalid) || rewritten != "" {
		t.Fatalf("script %q %v", rewritten, err)
	}
}
