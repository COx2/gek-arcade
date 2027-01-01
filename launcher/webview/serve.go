package main

import (
    "io/fs"
    "net/url"
    "path"
    "strings"

    "github.com/crgimenes/glaze"
)

const scheme = "gek-arcade"

// The types are listed here, because the ones of the system depend on its settings.
var types = map[string]string{
    ".html": "text/html; charset=utf-8",
    ".js":   "text/javascript; charset=utf-8",
    ".json": "application/json",
    ".ttf":  "font/ttf",
    ".wasm": "application/wasm",
}

// serve answers the requests of the page with the files in web. Anything else is not found.
func serve(web fs.FS) glaze.SchemeHandler {
    return func(r *glaze.SchemeRequest) *glaze.SchemeResponse {
        u, err := url.Parse(r.URL)
        if err != nil {
            return nil
        }
        body, err := fs.ReadFile(web, strings.TrimPrefix(u.Path, "/"))
        if err != nil {
            return nil
        }
        return &glaze.SchemeResponse{Body: body, MIMEType: types[path.Ext(u.Path)]}
    }
}
