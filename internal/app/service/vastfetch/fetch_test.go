package vastfetch

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoadFollowsWrapperAndSeesVPAID(t *testing.T) {
	inline := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		fmt.Fprint(w, `<VAST version="3.0"><Ad><InLine><Creatives><Creative><Linear>
<Duration>00:00:12</Duration>
<MediaFiles>
<MediaFile type="video/mp4" width="300" height="250">https://cdn.example/a.mp4</MediaFile>
<MediaFile type="application/javascript" apiFramework="VPAID">https://cdn.example/v.js</MediaFile>
</MediaFiles>
</Linear></Creative></Creatives></InLine></Ad></VAST>`)
	}))
	defer inline.Close()
	wrap := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `<VAST version="3.0"><Ad><Wrapper><VASTAdTagURI>%s</VASTAdTagURI></Wrapper></Ad></VAST>`, inline.URL)
	}))
	defer wrap.Close()

	f := &Fetcher{Client: wrap.Client(), AllowPrivate: true}
	info, err := f.Load(context.Background(), wrap.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !info.VPAID {
		t.Fatal("expected VPAID from inline")
	}
	if info.Duration != 12 {
		t.Fatalf("duration %d", info.Duration)
	}
}

func TestLoadRejectsPrivate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<VAST version="3.0"><Ad><InLine><Creatives><Creative><Linear>
<MediaFiles><MediaFile type="video/mp4">https://cdn.example/a.mp4</MediaFile></MediaFiles>
</Linear></Creative></Creatives></InLine></Ad></VAST>`)
	}))
	defer srv.Close()
	if _, err := Load(context.Background(), srv.URL); err == nil || !strings.Contains(err.Error(), "частный") {
		t.Fatalf("err=%v", err)
	}
}

func TestLoadRejectsUploadURL(t *testing.T) {
	if _, err := Load(context.Background(), "http://localhost/media/clip.mp4"); err == nil {
		t.Fatal("expected error")
	}
}
