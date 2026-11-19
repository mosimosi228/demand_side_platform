package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/domain"

	"github.com/google/uuid"
)

const uploadDir = "data/uploads"

var uploadTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
	"image/webp": ".webp",
	"video/mp4":  ".mp4",
	"video/webm": ".webm",
}

// UploadMedia stores a banner image or a video file and returns its public URL.
func UploadMedia(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		answer.Err(w, r, fmt.Errorf("%w: file", domain.ErrValidation))
		return
	}
	src, header, err := r.FormFile("file")
	if err != nil {
		answer.Err(w, r, fmt.Errorf("%w: file", domain.ErrValidation))
		return
	}
	defer src.Close()

	buf := make([]byte, 512)
	n, _ := io.ReadFull(src, buf)
	buf = buf[:max(n, 0)]
	kind := sniffUpload(buf, header.Header.Get("Content-Type"))
	ext, ok := uploadTypes[kind]
	if !ok {
		answer.Err(w, r, fmt.Errorf("%w: file type", domain.ErrValidation))
		return
	}
	if _, err = src.Seek(0, io.SeekStart); err != nil {
		answer.Err(w, r, err)
		return
	}
	if err = os.MkdirAll(uploadDir, 0o755); err != nil {
		answer.Err(w, r, err)
		return
	}
	name := uuid.NewString() + ext
	dst, err := os.Create(filepath.Join(uploadDir, name))
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	defer dst.Close()
	if _, err = io.Copy(dst, src); err != nil {
		answer.Err(w, r, err)
		return
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	answer.JSON(w, r, map[string]string{
		"url":  scheme + "://" + r.Host + "/media/" + name,
		"mime": kind,
	})
}

func sniffUpload(head []byte, header string) string {
	if len(head) >= 12 && string(head[0:4]) == "RIFF" && string(head[8:12]) == "WEBP" {
		return "image/webp"
	}
	detected := http.DetectContentType(head)
	if _, ok := uploadTypes[detected]; ok {
		return detected
	}
	header = strings.ToLower(strings.TrimSpace(strings.Split(header, ";")[0]))
	if _, ok := uploadTypes[header]; ok {
		return header
	}
	return detected
}
