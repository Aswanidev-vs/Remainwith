package validate

import "strings"

const DefaultAllowedOrigins = "https://remainwith.aswanidev.xyz,https://remainwith.pages.dev,https://*.remainwith.pages.dev,https://remainwith-backend.resonant-uncharted28.workers.dev,http://localhost:5173,http://127.0.0.1:4173"

// IsAllowedOrigin checks an Origin header against a comma-separated allowlist.
// Entries may be exact origins or use a single leading wildcard subdomain, e.g.
// https://*.remainwith.pages.dev.
func IsAllowedOrigin(origin, allowlist string) bool {
	if origin == "" {
		return false
	}
	for _, entry := range strings.Split(allowlist, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if strings.HasPrefix(entry, "https://*.") {
			suffix := strings.TrimPrefix(entry, "https://*.")
			if strings.HasPrefix(origin, "https://") && strings.HasSuffix(origin, "."+suffix) {
				return true
			}
			continue
		}
		if strings.EqualFold(origin, entry) {
			return true
		}
	}
	return false
}
