package validate

import "testing"

func TestIsSafeContentType(t *testing.T) {
	for _, ct := range []string{"text/html", "TEXT/HTML", "image/svg+xml", "text/javascript", "application/javascript", "application/xhtml+xml"} {
		if IsSafeContentType(ct) {
			t.Fatalf("expected %q to be rejected", ct)
		}
	}
	for _, ct := range []string{"image/png", "text/plain; charset=utf-8", "application/octet-stream", "application/pdf"} {
		if !IsSafeContentType(ct) {
			t.Fatalf("expected %q to be allowed", ct)
		}
	}
}

func TestAttachmentName(t *testing.T) {
	cases := map[string]string{
		"u/1/abc-notes.txt": "abc-notes.txt",
		"u/1/abc-a\"b.txt":  "abc-ab.txt",
		"u/1/.":             "download",
		"":                  "download",
	}
	for key, want := range cases {
		if got := AttachmentName(key); got != want {
			t.Fatalf("AttachmentName(%q) = %q, want %q", key, got, want)
		}
	}
}
