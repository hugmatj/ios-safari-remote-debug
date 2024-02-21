package server

import (
	"fmt"
	"net/http"
)

func AddTrailingSlash(w http.ResponseWriter, r *http.Request) {
	var newPath string
	if r.URL.RawQuery != "" {
		newPath = fmt.Sprintf("%s/?%s", r.URL.Path, r.URL.RawQuery)
	} else {
		newPath = fmt.Sprintf("%s/", r.URL.Path)
	}
	http.Redirect(w, r, newPath, http.StatusMovedPermanently)
}