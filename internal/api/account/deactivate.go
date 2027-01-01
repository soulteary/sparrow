package account

import (
	"net/http"

	"github.com/soulteary/sparrow/internal/mock"
	"github.com/soulteary/sparrow/internal/server"
)

func Deactivate(w http.ResponseWriter, r *http.Request) {
	server.WriteJSON(w, http.StatusOK, mock.Deactivate())
}
