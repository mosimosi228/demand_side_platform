package vastfetch

import "testing"

func TestParseInlineVPAID(t *testing.T) {
	info, err := Parse([]byte(`<?xml version="1.0"?>
<VAST version="3.0">
  <Ad>
    <InLine>
      <Creatives>
        <Creative>
          <Linear>
            <Duration>00:00:15</Duration>
            <MediaFiles>
              <MediaFile type="video/mp4" width="640" height="360"><![CDATA[https://cdn.example/clip.mp4]]></MediaFile>
              <MediaFile type="application/javascript" apiFramework="VPAID" width="640" height="360"><![CDATA[https://cdn.example/vpaid.js]]></MediaFile>
            </MediaFiles>
          </Linear>
        </Creative>
      </Creatives>
    </InLine>
  </Ad>
</VAST>`))
	if err != nil {
		t.Fatal(err)
	}
	if !info.VPAID {
		t.Fatal("expected VPAID")
	}
	if info.Duration != 15 || info.Width != 640 || info.Height != 360 {
		t.Fatalf("meta %#v", info)
	}
	if len(info.Mimes) < 1 || info.Mimes[0] != "video/mp4" {
		t.Fatalf("mimes %#v", info.Mimes)
	}
}

func TestParseInlineWithoutVPAID(t *testing.T) {
	info, err := Parse([]byte(`<VAST version="3.0"><Ad><InLine><Creatives><Creative><Linear>
<Duration>00:00:08</Duration>
<MediaFiles><MediaFile type="video/webm" width="1280" height="720">https://cdn.example/a.webm</MediaFile></MediaFiles>
</Linear></Creative></Creatives></InLine></Ad></VAST>`))
	if err != nil {
		t.Fatal(err)
	}
	if info.VPAID {
		t.Fatal("unexpected VPAID")
	}
	if info.Duration != 8 {
		t.Fatalf("duration %d", info.Duration)
	}
}

func TestParseWrapper(t *testing.T) {
	info, err := Parse([]byte(`<VAST version="3.0"><Ad><Wrapper><VASTAdTagURI>
  https://ssp.example/next.xml
</VASTAdTagURI></Wrapper></Ad></VAST>`))
	if err != nil {
		t.Fatal(err)
	}
	if info.NextURL != "https://ssp.example/next.xml" {
		t.Fatalf("next %q", info.NextURL)
	}
	if info.VPAID || len(info.Mimes) != 0 {
		t.Fatalf("wrapper parsed as inline %#v", info)
	}
}

func TestParseNotVast(t *testing.T) {
	if _, err := Parse([]byte(`<html>no</html>`)); err == nil {
		t.Fatal("expected error")
	}
}

func TestIsUploadURL(t *testing.T) {
	if !IsUploadURL("http://localhost/media/clip.mp4") {
		t.Fatal("file")
	}
	if IsUploadURL("https://ssp.example/vast.xml") {
		t.Fatal("tag")
	}
	if !IsUploadURL("cdn://creatives/x.mp4") {
		t.Fatal("cdn file")
	}
	if IsUploadURL("cdn://creatives/x.xml") {
		t.Fatal("cdn xml")
	}
}
