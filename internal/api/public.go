package api

import (
	"net/http"

	"github.com/soulteary/sparrow/internal/api/conversation"
	"github.com/soulteary/sparrow/internal/define"
	"github.com/soulteary/sparrow/internal/mock"
	"github.com/soulteary/sparrow/internal/server"
)

func Public(mux *http.ServeMux) {
	mux.HandleFunc("GET /public-api/conversation_limit", func(w http.ResponseWriter, r *http.Request) {
		if define.ENABLE_MOCK {
			server.WriteJSON(w, http.StatusOK, mock.GetConversationLimit())
		} else {
			server.WriteJSON(w, http.StatusOK, conversation.GetConversationLimit())
		}
	})
}
