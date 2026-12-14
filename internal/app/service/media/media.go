// Package media кладёт загруженные креативы в S3, если CDN настроена.
// В базе хранится ключ cdn://creatives/{sha256}{ext}, публичный URL собирается при чтении.
package media

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/mosimosi228/kit/blob"
)

const Scheme = "cdn://"

var (
	store      *blob.Client
	publicBase string
)

// Init запоминает клиент бакета на процесс. nil — загрузки остаются на диске.
func Init(c *blob.Client) {
	store = c
	if c == nil {
		publicBase = ""
		return
	}
	publicBase = strings.TrimRight(c.PublicURL(""), "/")
}

// SetPublicBase подменяет базу, с которой IsUploadVideo узнаёт уже развёрнутый URL.
// Прод ставит её в Init. Тесты бида подменяют строку без живого бакета.
func SetPublicBase(base string) {
	publicBase = strings.TrimRight(strings.TrimSpace(base), "/")
}

// Enabled — бакет открыт, новые файлы пишутся в него.
func Enabled() bool {
	return store != nil
}

// PublicBase — префикс публичных ссылок без завершающего слэша. Пусто, если CDN нет.
func PublicBase() string {
	return publicBase
}

// KeyOf возвращает ключ объекта, если raw — ссылка на наш бакет.
func KeyOf(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(strings.ToLower(raw), Scheme) {
		return "", false
	}
	key := strings.TrimPrefix(raw[len(Scheme):], "/")
	if key == "" {
		return "", false
	}
	return key, true
}

// Ref собирает значение для базы: Ref("creatives/x.mp4") == "cdn://creatives/x.mp4".
func Ref(key string) string {
	return Scheme + strings.TrimPrefix(key, "/")
}

// Resolve разворачивает cdn:// в публичный URL.
// Обычную ссылку возвращает как есть. false — это ключ CDN, а бакет не открыт.
func Resolve(raw string) (string, bool) {
	key, ok := KeyOf(raw)
	if !ok {
		return raw, true
	}
	if store == nil {
		return "", false
	}
	return store.PublicURL(key), true
}

// IsUploadVideo сообщает, что адрес — загруженный ролик, а не VAST link.
// Свой файл: /media/, ключ cdn:// или URL, который начинается с публичной базы CDN.
func IsUploadVideo(raw string) bool {
	text := strings.TrimSpace(raw)
	if text == "" {
		return false
	}
	lower := strings.ToLower(text)
	if strings.HasPrefix(lower, Scheme) {
		return videoExt(lower[len(Scheme):])
	}
	if base := PublicBase(); base != "" && strings.HasPrefix(lower, strings.ToLower(base)+"/") {
		return videoExt(lower)
	}
	path := text
	if u, err := url.Parse(text); err == nil && u.Path != "" {
		path = u.Path
	}
	path = strings.ToLower(path)
	if !strings.Contains(path, "/media/") {
		return false
	}
	return videoExt(path)
}

func videoExt(path string) bool {
	if i := strings.IndexAny(path, "?#"); i >= 0 {
		path = path[:i]
	}
	return strings.HasSuffix(path, ".mp4") || strings.HasSuffix(path, ".webm")
}

// Store кладёт файл в бакет под creatives/{name} и возвращает cdn://creatives/{name}.
// Тот же ключ уже в бакете — повторно не заливает.
func Store(ctx context.Context, name, path, mime string) (string, error) {
	if store == nil {
		return "", fmt.Errorf("media: cdn is not configured")
	}
	key := "creatives/" + name
	exists, err := store.Exists(ctx, key)
	if err != nil {
		return "", err
	}
	if exists {
		return Ref(key), nil
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if err = store.Put(ctx, key, f, info.Size(), mime); err != nil {
		return "", err
	}
	return Ref(key), nil
}
