package bidrequest

import "strings"

// ClientKind — тип клиента в имени справочника.
// App — реклама внутри приложения, Webview — встроенный браузер, Browser — обычный браузер.
type ClientKind string

const (
	ClientApp     ClientKind = "App"
	ClientWebview ClientKind = "Webview"
	ClientBrowser ClientKind = "Browser"
)

// clientKind выбирает суффикс. webview == nil значит, что биржа поле не прислала.
// Признак webview важнее объекта app: и сайт, и приложение с этим флагом — Webview.
// Без флага app даёт App, всё остальное — Browser.
func clientKind(inApp bool, webview *bool) ClientKind {
	if webview != nil && *webview {
		return ClientWebview
	}
	if inApp {
		return ClientApp
	}
	return ClientBrowser
}

// SuffixedName собирает имя справочника. Пустой бренд суффикс не получает.
func SuffixedName(base string, kind ClientKind) string {
	base = strings.TrimSpace(base)
	if base == "" || kind == "" {
		return ""
	}
	return base + " (" + string(kind) + ")"
}

// SplitClientName отделяет известный суффикс в конце имени.
// ok == false — суффикса нет, base равен исходному имени.
func SplitClientName(name string) (base string, kind ClientKind, ok bool) {
	name = strings.TrimSpace(name)
	for _, item := range []ClientKind{ClientWebview, ClientBrowser, ClientApp} {
		suffix := " (" + string(item) + ")"
		if !strings.HasSuffix(name, suffix) {
			continue
		}
		base = strings.TrimSpace(strings.TrimSuffix(name, suffix))
		if base == "" {
			return "", "", false
		}
		return base, item, true
	}
	return name, "", false
}
