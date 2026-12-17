package verification

import (
	"embed"
	"net/http"
)

//go:embed web/*
var assets embed.FS

// Register mounts the Mini App page and API under /verify/ on mux.
func (api *API) Register(mux *http.ServeMux) {
	mux.Handle("POST /verify/api", api)
	for route, file := range map[string]string{"/verify/{$}": "index.html", "/verify/style.css": "style.css", "/verify/app.js": "app.js"} {
		mux.HandleFunc("GET "+route, func(writer http.ResponseWriter, request *http.Request) {
			writer.Header().Set("Cache-Control", "no-store")
			writer.Header().Set("Referrer-Policy", "no-referrer")
			writer.Header().Set("X-Content-Type-Options", "nosniff")
			writer.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' https://telegram.org https://challenges.cloudflare.com; frame-src https://challenges.cloudflare.com; style-src 'self'; base-uri 'none'; form-action 'none'; object-src 'none'")
			http.ServeFileFS(writer, request, assets, "web/"+file)
		})
	}
}
