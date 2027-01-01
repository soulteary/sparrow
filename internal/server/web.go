package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/soulteary/sparrow/internal/define"
)

func WriteJSON(w http.ResponseWriter, status int, data any) {
	body, err := json.Marshal(data)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	w.Write(body)
}

func Handler(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		defer func() {
			if p := recover(); p != nil {
				if err, ok := p.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					return
				}
				log.Printf("request panic: %v", p)
				w.WriteHeader(http.StatusInternalServerError)
			}
			log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
		}()

		if exactMatch(mux, r) {
			mux.ServeHTTP(w, r)
			return
		}

		// Preserve method-specific slash redirects. Unregistered methods, including
		// HEAD on GET routes, must still produce a plain 404.
		alternate := *r.URL
		if strings.HasSuffix(alternate.Path, "/") {
			alternate.Path = strings.TrimSuffix(alternate.Path, "/")
		} else {
			alternate.Path += "/"
		}
		check := *r
		check.URL = &alternate
		// The conversation route also redirects an empty id.
		emptyID := (r.Method == http.MethodGet || r.Method == http.MethodPatch) &&
			(r.URL.Path == "/backend-api/conversation/" || r.URL.Path == "/backend-api/conversation//")
		if emptyID || exactMatch(mux, &check) {
			alternate.RawPath = ""
			code := http.StatusTemporaryRedirect
			if r.Method == http.MethodGet {
				code = http.StatusMovedPermanently
			}
			http.Redirect(w, r, alternate.RequestURI(), code)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("404 page not found"))
	})
}

func exactMatch(mux *http.ServeMux, r *http.Request) bool {
	// Match the decoded path without ServeMux's implicit path cleanup.
	// A dot or double dot can be an opaque path parameter.
	if strings.Contains(r.URL.Path, "//") {
		return false
	}
	r.URL.RawPath = ""
	if strings.Contains(r.URL.Path, "/.") {
		parts := strings.Split(r.URL.EscapedPath(), "/")
		for i, part := range parts {
			if part == "." || part == ".." {
				parts[i] = strings.ReplaceAll(part, ".", "%2E")
			}
		}
		r.URL.RawPath = strings.Join(parts, "/")
	}
	_, pattern := mux.Handler(r)
	return strings.HasPrefix(pattern, r.Method+" ")
}

func Launched(handler http.Handler) {
	GracefulExit(func() {
		if err := http.ListenAndServe(define.APP_PORT, handler); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Program start error: %s\n", err)
		}
	})
}
