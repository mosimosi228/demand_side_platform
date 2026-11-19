package domain

// BannerAsk is what the impression asks of a banner.
// Sizes are the main size plus format sizes. Blocked types are OpenRTB btype values.
type BannerAsk struct {
	Width   int32
	Height  int32
	Sizes   [][2]int32
	Mimes   []string
	Blocked []int32
}

// NativeAssetAsk is one requested native asset.
// Width and Height set the image aspect. Zero means the request did not ask for a shape.
type NativeAssetAsk struct {
	Code     int32
	Required bool
	Image    bool
	Width    int32
	Height   int32
}

// DisplayFits reports whether the banner creative already has the type, MIME and size the impression asks for.
func DisplayFits(creative DisplayCreative, ask BannerAsk) bool {
	kind := int32(2)
	if creative.IframeURL != "" && creative.ImageURL == "" {
		kind = 4
	}
	for _, blocked := range ask.Blocked {
		if blocked == kind {
			return false
		}
	}
	if len(ask.Mimes) > 0 && !mimeListed(creative.Mime, ask.Mimes) {
		return false
	}
	return sizeListed(creative.Width, creative.Height, ask)
}

// NativeFits reports whether the native creative already has the requested assets and image aspect.
func NativeFits(creative NativeCreative, asks []NativeAssetAsk) bool {
	for _, ask := range asks {
		if !ask.Required && !(ask.Image && ask.Width > 0 && ask.Height > 0) {
			continue
		}
		asset, ok := assetByCode(creative.Assets, ask.Code)
		if ask.Required && !ok {
			return false
		}
		if !ok || !ask.Image || ask.Width < 1 || ask.Height < 1 {
			continue
		}
		if asset.Width < 1 || asset.Height < 1 || aspect(asset.Width, asset.Height) != aspect(ask.Width, ask.Height) {
			return false
		}
	}
	return true
}

func assetByCode(assets []NativeAsset, code int32) (NativeAsset, bool) {
	for _, asset := range assets {
		if asset.Code == code {
			return asset, true
		}
	}
	return NativeAsset{}, false
}

func mimeListed(mime string, list []string) bool {
	if mime == "" {
		return false
	}
	for _, item := range list {
		if item == mime {
			return true
		}
	}
	return false
}

func sizeListed(width, height int32, ask BannerAsk) bool {
	if width < 1 || height < 1 {
		return ask.Width < 1 && ask.Height < 1 && len(ask.Sizes) == 0
	}
	if ask.Width < 1 && ask.Height < 1 && len(ask.Sizes) == 0 {
		return true
	}
	if ask.Width > 0 && ask.Height > 0 && width == ask.Width && height == ask.Height {
		return true
	}
	for _, size := range ask.Sizes {
		if width == size[0] && height == size[1] {
			return true
		}
	}
	return false
}

func aspect(width, height int32) [2]int32 {
	div := gcd(width, height)
	return [2]int32{width / div, height / div}
}

func gcd(a, b int32) int32 {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}
