package remoteimage

import "testing"

func TestValidateURL(t *testing.T) {
	if err := ValidateURL("https://cdn.example/banner.jpg"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateURL("https://www.lets.havelook.at/medrect"); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{
		"",
		"javascript:alert(1)",
		"file:///etc/passwd",
		"https://localhost/a.jpg",
		"http://127.0.0.1/a.jpg",
		"http://10.1.1.1/a.jpg",
		"http://169.254.169.254/latest",
		"http://user:pass@cdn.example/a.jpg",
	} {
		if err := ValidateURL(raw); err == nil {
			t.Fatalf("allowed %s", raw)
		}
	}
}
