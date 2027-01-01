package conversations

import (
	"fmt"
	"net/http"

	"github.com/soulteary/sparrow/internal/define"
	"github.com/soulteary/sparrow/internal/mock"
	"github.com/soulteary/sparrow/internal/server"
)

func GetConversationList(w http.ResponseWriter, r *http.Request) {
	// TODO bind user
	userID := r.Header.Get("x-user-id")
	if userID != "" {
		fmt.Println("[user]", userID)
	} else {
		userID = define.DEFAULT_USER_NAME
	}
	server.WriteJSON(w, http.StatusOK, mock.GetConversationList(userID))
}

func ClearConversationList(w http.ResponseWriter, r *http.Request) {
	// TODO bind user
	userID := r.Header.Get("x-user-id")
	if userID != "" {
		fmt.Println("[user]", userID)
	} else {
		userID = define.DEFAULT_USER_NAME
	}
	server.WriteJSON(w, http.StatusOK, mock.ClearConversationList(userID))
}
