package validate

import "testing"

func TestIsAllowedOrigin(t *testing.T) {
	list := "https://remainwith.aswanidev.xyz, https://*.remainwith.pages.dev ,http://localhost:5173"
	allowed := []string{
		"https://remainwith.aswanidev.xyz",
		"https://main.remainwith.pages.dev",
		"http://localhost:5173",
	}
	for _, origin := range allowed {
		if !IsAllowedOrigin(origin, list) {
			t.Fatalf("expected %q to be allowed", origin)
		}
	}
	denied := []string{"https://evil.example", "https://remainwith.pages.dev.evil.com", "", "http://localhost:9999"}
	for _, origin := range denied {
		if IsAllowedOrigin(origin, list) {
			t.Fatalf("expected %q to be denied", origin)
		}
	}
}
