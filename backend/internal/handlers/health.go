package handlers

import (
	"net/http"
	"time"
)

func Health(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"service": "remainwith-backend",
		"time":    time.Now().UTC().Format(time.RFC3339Nano),
	})
}
