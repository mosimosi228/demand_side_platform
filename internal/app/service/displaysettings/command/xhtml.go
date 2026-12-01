package command

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"ad-network/demand/internal/app/service/remoteimage"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bannerhtml"
	"github.com/google/uuid"
)

// resolve превращает вставленный XHTML в поля обычной картинки.
// Текст фрагмента в результат не входит. target_url здесь нет: его присылает форма креатива.
func resolve(ctx context.Context, in CreateInput) (CreateInput, error) {
	fragment := strings.TrimSpace(in.XHTML)
	if fragment == "" {
		return in, nil
	}
	if filled(in.ImageURL) || filled(in.IframeURL) {
		return CreateInput{}, fmt.Errorf("%w: xhtml or image or iframe", domain.ErrValidation)
	}
	banner, err := bannerhtml.ParseWith(fragment, func(imageURL string) (string, error) {
		return remoteimage.MIME(ctx, imageURL)
	})
	if err != nil {
		return CreateInput{}, fmt.Errorf("%w: %s", domain.ErrValidation, err.Error())
	}
	pixels, err := mergePixels(in.Pixels, banner.Pixels)
	if err != nil {
		return CreateInput{}, fmt.Errorf("%w: pixels", domain.ErrValidation)
	}
	in.XHTML = ""
	in.Width = int32(banner.Width)
	in.Height = int32(banner.Height)
	in.ImageURL = strPtr(banner.ImageURL)
	in.MimeType = strPtr(banner.MIME)
	in.IframeURL = nil
	in.RedirectURL = strPtr(banner.ClickURL)
	in.Pixels = pixels
	if banner.Alt == "" {
		in.AltText = nil
	} else {
		in.AltText = strPtr(banner.Alt)
	}
	return in, nil
}

func mergePixels(raw json.RawMessage, extra []string) (json.RawMessage, error) {
	if len(extra) == 0 {
		return raw, nil
	}
	var listed []string
	if len(raw) > 0 && string(raw) != "null" {
		if err := json.Unmarshal(raw, &listed); err != nil {
			return nil, err
		}
	}
	seen := make(map[string]struct{}, len(listed)+len(extra))
	out := make([]string, 0, len(listed)+len(extra))
	for _, item := range append(listed, extra...) {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	if len(out) == 0 {
		return nil, nil
	}
	body, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	return body, nil
}

func prepare(ctx context.Context, in CreateInput) (CreateInput, error) {
	in, err := resolve(ctx, in)
	if err != nil {
		return CreateInput{}, err
	}
	if in.CreativeID == uuid.Nil || in.Width < 1 || in.Height < 1 {
		return CreateInput{}, fmt.Errorf("%w: display settings", domain.ErrValidation)
	}
	hasImage := filled(in.ImageURL)
	hasIframe := filled(in.IframeURL)
	if hasImage == hasIframe {
		return CreateInput{}, fmt.Errorf("%w: image or iframe", domain.ErrValidation)
	}
	if hasImage && (!filled(in.MimeType) || !filled(in.RedirectURL)) {
		return CreateInput{}, fmt.Errorf("%w: image mime and redirect", domain.ErrValidation)
	}
	if len(in.Pixels) > 0 && !json.Valid(in.Pixels) {
		return CreateInput{}, fmt.Errorf("%w: pixels", domain.ErrValidation)
	}
	in.XHTML = ""
	return in, nil
}

func filled(value *string) bool {
	return value != nil && strings.TrimSpace(*value) != ""
}

func strPtr(value string) *string {
	return &value
}
