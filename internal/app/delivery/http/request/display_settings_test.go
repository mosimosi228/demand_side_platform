package request

import "testing"

func TestRejectKindChange(t *testing.T) {
	iframe := "https://cdn.example/frame.html"
	image := "https://cdn.example/banner.jpg"
	iframeReq := CreateDisplaySettings{IframeURL: &iframe}
	imageReq := CreateDisplaySettings{ImageURL: &image}
	if err := iframeReq.RejectKindChange(true); err != nil {
		t.Fatal(err)
	}
	if err := imageReq.RejectKindChange(false); err != nil {
		t.Fatal(err)
	}
	if err := imageReq.RejectKindChange(true); err == nil {
		t.Fatal("iframe creative must stay iframe")
	}
	if err := iframeReq.RejectKindChange(false); err == nil {
		t.Fatal("image creative must not become iframe")
	}
}
