package validate

import (
	"path"
	"strings"
)

// Active content can execute in the app's origin if served inline. Reject it at upload.
func IsSafeContentType(ct string) bool {
	switch strings.ToLower(strings.TrimSpace(ct)) {
	case "text/html", "application/xhtml+xml", "text/javascript", "application/javascript", "image/svg+xml":
		return false
	}
	return true
}

func AttachmentName(key string) string {
	name := path.Base(key)
	name = strings.ReplaceAll(name, "\"", "")
	name = strings.ReplaceAll(name, "\r", "")
	name = strings.ReplaceAll(name, "\n", "")
	if name == "" || name == "." || name == "/" {
		return "download"
	}
	return name
}
