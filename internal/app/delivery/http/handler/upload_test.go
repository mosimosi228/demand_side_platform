package handler

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestUploadMediaImageRules(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	ok := postUpload(t, pngBytes(t, 300, 250), "banner.png", "image/png")
	if ok.Code != http.StatusOK {
		t.Fatalf("status %d body %s", ok.Code, ok.Body.String())
	}
	var first map[string]string
	if err := json.Unmarshal(ok.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	if first["mime"] != "image/png" || first["url"] == "" {
		t.Fatalf("body %#v", first)
	}

	again := postUpload(t, pngBytes(t, 300, 250), "other.png", "image/png")
	var second map[string]string
	if err := json.Unmarshal(again.Body.Bytes(), &second); err != nil {
		t.Fatal(err)
	}
	if second["url"] != first["url"] {
		t.Fatalf("duplicate stored again: %s vs %s", first["url"], second["url"])
	}
	matches, err := filepath.Glob("data/uploads/*.png")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 {
		t.Fatalf("png files: %v", matches)
	}

	bad := postUpload(t, pngBytes(t, 100, 40), "wide.png", "image/png")
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("bad ratio status %d", bad.Code)
	}
}

func TestUploadMediaVideoDuration(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	prev := probeVideoDuration
	t.Cleanup(func() { probeVideoDuration = prev })

	probeVideoDuration = func(context.Context, string) (int, error) { return 31, nil }
	long := postUpload(t, mp4Header(), "long.mp4", "video/mp4")
	if long.Code != http.StatusBadRequest {
		t.Fatalf("long status %d body %s", long.Code, long.Body.String())
	}

	probeVideoDuration = func(context.Context, string) (int, error) { return 30, nil }
	ok := postUpload(t, mp4Header(), "ok.mp4", "video/mp4")
	if ok.Code != http.StatusOK {
		t.Fatalf("ok status %d body %s", ok.Code, ok.Body.String())
	}
}

func TestUploadMediaTooBig(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	body := bytes.Repeat([]byte{0xff, 0xd8, 0xff, 0xdb}, int(maxUploadBytes))
	res := postUpload(t, body, "big.jpg", "image/jpeg")
	if res.Code != http.StatusBadRequest {
		t.Fatalf("status %d", res.Code)
	}
}

func TestWebpSize(t *testing.T) {
	raw := make([]byte, 30)
	copy(raw[0:4], "RIFF")
	binary.LittleEndian.PutUint32(raw[4:8], 22)
	copy(raw[8:12], "WEBP")
	copy(raw[12:16], "VP8X")
	binary.LittleEndian.PutUint32(raw[16:20], 10)
	w, h := 300, 250
	raw[24] = byte(w - 1)
	raw[25] = byte((w - 1) >> 8)
	raw[27] = byte(h - 1)
	raw[28] = byte((h - 1) >> 8)
	gotW, gotH, err := webpSize(raw)
	if err != nil || gotW != w || gotH != h {
		t.Fatalf("got %d %d %v", gotW, gotH, err)
	}
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func mp4Header() []byte {
	buf := make([]byte, 32)
	binary.BigEndian.PutUint32(buf[0:4], 24)
	copy(buf[4:8], "ftyp")
	copy(buf[8:12], "isom")
	return buf
}

func postUpload(t *testing.T, payload []byte, name, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = part.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err = form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/uploads", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	_ = contentType
	rec := httptest.NewRecorder()
	UploadMedia(rec, req)
	return rec
}
