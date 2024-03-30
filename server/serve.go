package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/urfave/cli/v2"
)

type key int

const (
	keyIosVersion key = iota
)

func getVersions(inputDir string) (iosVersions []string, err error) {
	iosVersionsDir := fmt.Sprintf("%s/debug/Protocols", inputDir)
	iosVersionsDirEntries, err := os.ReadDir(iosVersionsDir)
	if err != nil {
		return
	}
	iosVersions = make([]string, len(iosVersionsDirEntries))
	for i, v := range iosVersionsDirEntries {
		name := v.Name()
		name = strings.TrimSuffix(name, ".js")
		iosVersions[i] = name
	}
	return
}

func arrayIncludes(array []string, match string) bool {
	for _, v := range array {
		if v == match {
			return true
		}
	}
	return false
}

func ListenCommand(ctx *cli.Context) (err error) {
	inputDir := ctx.Path("input")
	iosValidVersions, err := getVersions(inputDir)
	if err != nil {
		return
	}
	router := chi.NewRouter()

	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Compress(5))

	router.Get("/debug/{iosVersion:[0-9]+\\.[0-9]}", AddTrailingSlash)
	router.Route("/debug/{iosVersion:[0-9]+\\.[0-9]}/", func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				iosVersion := chi.URLParam(r, "iosVersion")
				log.Default().Printf("iOS version: %s\n", iosVersion)
				log.Default().Printf("iOS valid versions: %v\n", iosValidVersions)
				if !arrayIncludes(iosValidVersions, iosVersion) {
					w.WriteHeader(http.StatusBadRequest)
					w.Write([]byte("Unsupported iOS version"))
					return
				}
				ctx := context.WithValue(r.Context(), keyIosVersion, iosVersion)
				next.ServeHTTP(w, r.WithContext(ctx))
			})
		})
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			if !r.URL.Query().Has("ws") {
				http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
			}
			http.ServeFile(w, r, fmt.Sprintf("%s/debug/index.html", inputDir))
		})
		r.Get("/Images/*", func(w http.ResponseWriter, r *http.Request) {
			iosVersion := r.Context().Value(keyIosVersion).(string)
			redirectTo := strings.Replace(r.URL.Path, fmt.Sprintf("/debug/%s", iosVersion), "/debug", 1)
			http.Redirect(w, r, redirectTo, http.StatusMovedPermanently)
		})
		r.Get("/Protocol/InspectorBackendCommands.js", func(w http.ResponseWriter, r *http.Request) {
			iosVersion := r.Context().Value(keyIosVersion).(string)
			http.ServeFile(w, r, fmt.Sprintf("%s/debug/Protocols/%s.js", inputDir, iosVersion))
		})
	})

	router.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		rctx := chi.RouteContext(r.Context())
		pathPrefix := strings.TrimSuffix(rctx.RoutePattern(), "/*")
		fs := http.StripPrefix(pathPrefix, http.FileServer(http.Dir(inputDir)))
		fs.ServeHTTP(w, r)
	})

	address := ctx.String("address")
	log.Default().Printf("Listening on %s\n", address)
	return http.ListenAndServe(address, router)
}
