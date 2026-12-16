package bidrequest

import "testing"

func TestClientKind(t *testing.T) {
	yes := true
	no := false
	cases := []struct {
		name    string
		inApp   bool
		webview *bool
		want    ClientKind
	}{
		{name: "webview site", webview: &yes, want: ClientWebview},
		{name: "webview app", inApp: true, webview: &yes, want: ClientWebview},
		{name: "app flag off", inApp: true, webview: &no, want: ClientApp},
		{name: "site flag off", webview: &no, want: ClientBrowser},
		{name: "app field missing", inApp: true, want: ClientApp},
		{name: "site field missing", want: ClientBrowser},
	}
	for _, tc := range cases {
		if got := clientKind(tc.inApp, tc.webview); got != tc.want {
			t.Fatalf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}

func TestSuffixedName(t *testing.T) {
	if got := SuffixedName(" Facebook ", ClientWebview); got != "Facebook (Webview)" {
		t.Fatal(got)
	}
	if got := SuffixedName("  ", ClientApp); got != "" {
		t.Fatal(got)
	}
	if got := SuffixedName("Chrome", ""); got != "" {
		t.Fatal(got)
	}
}

func TestSplitClientName(t *testing.T) {
	base, kind, ok := SplitClientName("Facebook (Webview)")
	if !ok || base != "Facebook" || kind != ClientWebview {
		t.Fatalf("%q %q %v", base, kind, ok)
	}
	base, kind, ok = SplitClientName("Chrome (Browser)")
	if !ok || base != "Chrome" || kind != ClientBrowser {
		t.Fatalf("%q %q %v", base, kind, ok)
	}
	base, kind, ok = SplitClientName("Safari (App)")
	if !ok || base != "Safari" || kind != ClientApp {
		t.Fatalf("%q %q %v", base, kind, ok)
	}
	base, kind, ok = SplitClientName("Chrome")
	if ok || base != "Chrome" || kind != "" {
		t.Fatalf("%q %q %v", base, kind, ok)
	}
	base, kind, ok = SplitClientName(" (App)")
	if ok || base != "(App)" || kind != "" {
		t.Fatalf("%q %q %v", base, kind, ok)
	}
}
