package handler

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/service/media"
	"ad-network/demand/internal/domain"

	"github.com/go-chi/render"
	"github.com/google/uuid"
)

const (
	uploadDir                 = "data/uploads"
	maxUploadBytes      int64 = 4 * 1024 * 1024
	maxVideoSeconds           = 30
	bannerAspectEpsilon       = 0.02
)

var uploadTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
	"image/webp": ".webp",
	"video/mp4":  ".mp4",
	"video/webm": ".webm",
}

// Пропорции баннеров IAB. Пиксельный размер может отличаться; пропорция должна совпасть в пределах 2%.
var bannerRatios = [][2]int{
	{300, 250},
	{336, 280},
	{728, 90},
	{970, 90},
	{970, 250},
	{160, 600},
	{120, 600},
	{300, 600},
	{320, 50},
	{320, 100},
	{300, 50},
	{300, 100},
	{468, 60},
	{250, 250},
	{300, 500},
	{900, 250},
}

var probeVideoDuration = ffprobeDuration

// UploadMedia сохраняет картинку баннера или видеофайл и возвращает публичный URL.
// Имя файла — SHA-256 байтов, поэтому одна и та же картинка не сохраняется дважды.
func UploadMedia(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+64<<10)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			answer.Err(w, r, fmt.Errorf("%w: файл больше 4 МБ", domain.ErrValidation))
			return
		}
		answer.Err(w, r, fmt.Errorf("%w: file", domain.ErrValidation))
		return
	}
	src, header, err := r.FormFile("file")
	if err != nil {
		answer.Err(w, r, fmt.Errorf("%w: file", domain.ErrValidation))
		return
	}
	defer src.Close()
	if header != nil && header.Size > maxUploadBytes {
		answer.Err(w, r, fmt.Errorf("%w: файл больше 4 МБ", domain.ErrValidation))
		return
	}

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

	tmp := filepath.Join(uploadDir, ".tmp-"+uuid.NewString())
	dst, err := os.Create(tmp)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	keep := false
	defer func() {
		_ = dst.Close()
		if !keep {
			_ = os.Remove(tmp)
		}
	}()

	hasher := sha256.New()
	written, err := io.Copy(io.MultiWriter(dst, hasher), src)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	if written > maxUploadBytes {
		answer.Err(w, r, fmt.Errorf("%w: файл больше 4 МБ", domain.ErrValidation))
		return
	}
	if err = dst.Close(); err != nil {
		answer.Err(w, r, err)
		return
	}

	if strings.HasPrefix(kind, "image/") {
		width, height, sizeErr := imageSize(tmp, kind)
		if sizeErr != nil {
			answer.Err(w, r, fmt.Errorf("%w: не удалось прочитать картинку", domain.ErrValidation))
			return
		}
		if !allowedBannerRatio(width, height) {
			answer.Err(w, r, fmt.Errorf("%w: соотношение сторон картинки не из списка IAB", domain.ErrValidation))
			return
		}
	}
	if strings.HasPrefix(kind, "video/") {
		seconds, probeErr := probeVideoDuration(r.Context(), tmp)
		if probeErr != nil {
			answer.Err(w, r, fmt.Errorf("%w: не удалось прочитать длительность ролика", domain.ErrValidation))
			return
		}
		if seconds <= 0 {
			answer.Err(w, r, fmt.Errorf("%w: не удалось прочитать длительность ролика", domain.ErrValidation))
			return
		}
		if seconds > maxVideoSeconds {
			answer.Err(w, r, fmt.Errorf("%w: ролик длиннее 30 секунд", domain.ErrValidation))
			return
		}
	}

	name := hex.EncodeToString(hasher.Sum(nil)) + ext
	if media.Enabled() {
		ref, putErr := media.Store(r.Context(), name, tmp, kind)
		if putErr != nil {
			_ = render.Render(w, r, answer.ErrBadGateway(putErr))
			return
		}
		answer.JSON(w, r, map[string]string{"url": ref, "mime": kind})
		return
	}
	finalPath := filepath.Join(uploadDir, name)
	if _, statErr := os.Stat(finalPath); statErr == nil {
		_ = os.Remove(tmp)
		keep = true
		answer.JSON(w, r, publicUpload(r, name, kind))
		return
	}
	if err = os.Rename(tmp, finalPath); err != nil {
		if _, statErr := os.Stat(finalPath); statErr == nil {
			answer.JSON(w, r, publicUpload(r, name, kind))
			return
		}
		answer.Err(w, r, err)
		return
	}
	keep = true
	answer.JSON(w, r, publicUpload(r, name, kind))
}

func publicUpload(r *http.Request, name, kind string) map[string]string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return map[string]string{
		"url":  scheme + "://" + r.Host + "/media/" + name,
		"mime": kind,
	}
}

func sniffUpload(head []byte, header string) string {
	if len(head) >= 12 && string(head[0:4]) == "RIFF" && string(head[8:12]) == "WEBP" {
		return "image/webp"
	}
	if len(head) >= 8 && string(head[4:8]) == "ftyp" {
		return "video/mp4"
	}
	if len(head) >= 4 && head[0] == 0x1a && head[1] == 0x45 && head[2] == 0xdf && head[3] == 0xa3 {
		return "video/webm"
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

func allowedBannerRatio(w, h int) bool {
	if w <= 0 || h <= 0 {
		return false
	}
	actual := float64(w) / float64(h)
	for _, size := range bannerRatios {
		ratio := float64(size[0]) / float64(size[1])
		if math.Abs(actual-ratio) <= ratio*bannerAspectEpsilon {
			return true
		}
	}
	return false
}

func imageSize(path, kind string) (int, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	if kind == "image/webp" {
		raw, err := io.ReadAll(io.LimitReader(f, maxUploadBytes))
		if err != nil {
			return 0, 0, err
		}
		return webpSize(raw)
	}
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0, err
	}
	return cfg.Width, cfg.Height, nil
}

func webpSize(b []byte) (int, int, error) {
	if len(b) < 16 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WEBP" {
		return 0, 0, errors.New("webp")
	}
	i := 12
	for i+8 <= len(b) {
		tag := string(b[i : i+4])
		size := int(binary.LittleEndian.Uint32(b[i+4 : i+8]))
		data := i + 8
		if size < 0 || data+size > len(b) {
			break
		}
		switch tag {
		case "VP8X":
			if size >= 10 {
				w := 1 + int(b[data+4]) + int(b[data+5])<<8 + int(b[data+6])<<16
				h := 1 + int(b[data+7]) + int(b[data+8])<<8 + int(b[data+9])<<16
				return w, h, nil
			}
		case "VP8 ":
			if size >= 10 && b[data+3] == 0x9d && b[data+4] == 0x01 && b[data+5] == 0x2a {
				w := int(binary.LittleEndian.Uint16(b[data+6:data+8])) & 0x3fff
				h := int(binary.LittleEndian.Uint16(b[data+8:data+10])) & 0x3fff
				return w, h, nil
			}
		case "VP8L":
			if size >= 5 && b[data] == 0x2f {
				bits := binary.LittleEndian.Uint32(b[data+1 : data+5])
				w := int(bits&0x3FFF) + 1
				h := int((bits>>14)&0x3FFF) + 1
				return w, h, nil
			}
		}
		i = data + size
		if size%2 == 1 {
			i++
		}
	}
	return 0, 0, errors.New("webp size")
}

func ffprobeDuration(ctx context.Context, path string) (int, error) {
	cmd := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-print_format", "json", "-show_format", path)
	out, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("ffprobe failed: %w", err)
	}
	raw := string(out)
	key := `"duration":`
	i := strings.Index(raw, key)
	if i < 0 {
		return 0, errors.New("ffprobe duration is empty")
	}
	rest := strings.TrimSpace(raw[i+len(key):])
	rest = strings.Trim(rest, `"`)
	end := 0
	for end < len(rest) && (rest[end] == '.' || (rest[end] >= '0' && rest[end] <= '9')) {
		end++
	}
	if end == 0 {
		return 0, errors.New("ffprobe duration is empty")
	}
	seconds, err := strconv.ParseFloat(rest[:end], 64)
	if err != nil {
		return 0, err
	}
	return int(seconds + 0.5), nil
}
