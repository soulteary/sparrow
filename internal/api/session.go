package api

import (
	"net/http"

	"github.com/soulteary/sparrow/internal/define"
	"github.com/soulteary/sparrow/internal/mock"
	"github.com/soulteary/sparrow/internal/server"
)

func AuthSession(mux *http.ServeMux) {
	if define.ENABLE_MOCK {
		mux.HandleFunc("GET /api/auth/session", func(w http.ResponseWriter, r *http.Request) {
			server.WriteJSON(w, http.StatusOK, mock.AuthSession())
		})
	} else {
		// TODO custom API
	}
}
