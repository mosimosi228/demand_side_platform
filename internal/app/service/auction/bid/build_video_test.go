package bid

import (
	"strings"
	"testing"

	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/app/service/media"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
)

func TestBuildVideoVASTFileIsInline(t *testing.T) {
	xml := buildVideoVAST(domain.VideoCreative{
		Creative: domain.Creative{ID: uuid.MustParse("11111111-1111-1111-1111-111111111111")},
		VastURL:  "http://localhost/media/clip.mp4",
		Mimes:    []string{"video/mp4"},
		Duration: 15,
		Width:    640,
		Height:   360,
	}, "", budget.Notices{}, nil, 0, 0)
	if !strings.Contains(xml, "<InLine>") || strings.Contains(xml, "<Wrapper>") {
		t.Fatalf("file should be InLine: %s", xml)
	}
	if !strings.Contains(xml, "clip.mp4") {
		t.Fatal("missing media url")
	}
}

func TestBuildVideoCDNFileIsInline(t *testing.T) {
	media.SetPublicBase("https://cdn.example.com")
	t.Cleanup(func() { media.SetPublicBase("") })
	xml := buildVideoVAST(domain.VideoCreative{
		Creative: domain.Creative{ID: uuid.MustParse("11111111-1111-1111-1111-111111111111")},
		VastURL:  "https://cdn.example.com/creatives/clip.mp4",
		Mimes:    []string{"video/mp4"},
		Duration: 15,
		Width:    640,
		Height:   360,
	}, "", budget.Notices{}, nil, 0, 0)
	if !strings.Contains(xml, "<InLine>") || strings.Contains(xml, "<Wrapper>") {
		t.Fatalf("cdn file should be InLine: %s", xml)
	}
	if !strings.Contains(xml, "<MediaFile") || !strings.Contains(xml, "https://cdn.example.com/creatives/clip.mp4") {
		t.Fatalf("missing media file: %s", xml)
	}
}

func TestBuildVideoVASTLinkIsWrapper(t *testing.T) {
	xml := buildVideoVAST(domain.VideoCreative{
		Creative: domain.Creative{ID: uuid.MustParse("11111111-1111-1111-1111-111111111111")},
		VastURL:  "https://ssp.example/vast.xml",
	}, "", budget.Notices{}, nil, 0, 0)
	if !strings.Contains(xml, "<Wrapper>") || !strings.Contains(xml, "https://ssp.example/vast.xml") {
		t.Fatalf("tag should be Wrapper: %s", xml)
	}
	if strings.Contains(xml, "<InLine>") {
		t.Fatal("unexpected InLine")
	}
}
