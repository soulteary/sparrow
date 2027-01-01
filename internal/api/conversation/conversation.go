package conversation

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	eb "github.com/soulteary/sparrow/components/event-broker"
	lcs "github.com/soulteary/sparrow/components/local-conversation-storage"
	sr "github.com/soulteary/sparrow/components/stream-responser"
	claude "github.com/soulteary/sparrow/connectors/claude"
	midjourney "github.com/soulteary/sparrow/connectors/mid-journey"
	"github.com/soulteary/sparrow/internal/datatypes"
	"github.com/soulteary/sparrow/internal/define"
	"github.com/soulteary/sparrow/internal/mock"
	"github.com/soulteary/sparrow/internal/server"
)

func GetConversationById(w http.ResponseWriter, r *http.Request) {
	if !define.ENABLE_HISTORY_LIST {
		server.WriteJSON(w, http.StatusForbidden, "History needs to be enabled")
	} else {
		id := r.PathValue("id")

		// TODO bind user
		userID := r.Header.Get("x-user-id")
		if userID != "" {
			fmt.Println("[user]", userID)
		} else {
			userID = define.DEFAULT_USER_NAME
		}

		server.WriteJSON(w, http.StatusOK, mock.GetConversationById(userID, id))
	}
}

func UpdateConversation(w http.ResponseWriter, r *http.Request) {
	type RequestBody struct {
		IsVisible bool `json:"is_visible"`
	}
	var requestBody RequestBody
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		server.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if !requestBody.IsVisible {
		// TODO bind user
		userID := r.Header.Get("x-user-id")
		if userID != "" {
			fmt.Println("[user]", userID)
		} else {
			userID = define.DEFAULT_USER_NAME
		}

		id := r.PathValue("id")
		mock.ClearConversationByID(userID, id)
	}

	server.WriteJSON(w, http.StatusOK, datatypes.UpdateConversationResponse{Success: true})
}

// The client expects plain error text with a JSON content type on this endpoint.
func writeConversationError(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusTeapot)
	w.Write([]byte(message))
}

func CreateConversation(brokerPool *eb.BrokersPool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, data, err := sr.ParseConversationBody(r.Body)
		if err != nil {
			writeConversationError(w, err.Error())
			return
		}

		if data.ParentMessageID == "" {
			writeConversationError(w, "missing id")
			return
		}

		if data.ConversationID == "" {
			if data.Action == "next" && len(data.Messages) == 1 && strings.EqualFold(data.Messages[0].Author.Role, "user") {
				data.ConversationID = data.ParentMessageID
			} else {
				fmt.Println("unhandle missing conversation id")
			}
		}
		fmt.Println("[conversation]", data.ParentMessageID, data.ConversationID)
		r.Header.Set("x-conversation-id", data.ConversationID)
		r.Header.Set("x-parent-message-id", data.ParentMessageID)

		// TODO bind user
		userID := r.Header.Get("x-user-id")
		if userID != "" {
			fmt.Println("[user]", userID)
		} else {
			userID = define.DEFAULT_USER_NAME
		}

		if len(data.Messages) == 0 || len(data.Messages[0].Content.Parts) == 0 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		broker := brokerPool.GetBroker(userID, data.ConversationID, data.ParentMessageID)
		if broker == nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		userModel := strings.TrimSpace(strings.ToLower(data.Model))
		userPrompt := strings.TrimSpace(data.Messages[0].Content.Parts[0])
		parentMessageID := data.ParentMessageID
		messageID := define.GenerateUUID()
		nextMessageID := data.Messages[0].ID

		if define.DEV_MODE {
			fmt.Println("[user request]", "Model:", userModel)
			fmt.Println("[user request]", "Prompt:", userPrompt)
			fmt.Println("[user request]", "Data:", data)
			fmt.Println()
		}

		if lcs.IsRootMessage(userID, data.ConversationID, parentMessageID) {
			lcs.SetRootMessage(userID, parentMessageID, messageID, userPrompt)
		} else {
			lcs.SetMessage(userID, parentMessageID, messageID, userPrompt, true)
		}
		lcs.SetMessage(userID, messageID, nextMessageID, userPrompt, true)

		messageChan := make(eb.EventChan)

		switch userModel {
		case datatypes.MODEL_MIDJOURNEY.Slug:
			message := midjourney.BuildMessage(data.ConversationID, parentMessageID, messageID, nextMessageID, userPrompt)
			midjourney.PostMessage(midjourney.GetConn(false), message)
			broker.Serve(w, r, messageChan)
			return
		case datatypes.MODEL_FLAGSTUDIO.Slug:
			streamGenerated := sr.StreamBuilder(userID, data.ConversationID, parentMessageID, messageID, nextMessageID, userModel, broker, userPrompt, sr.MSG_STATUS_AUTO_MODE)
			if streamGenerated {
				broker.Serve(w, r, messageChan)
			}
			return
		case datatypes.MODEL_CLAUDE.Slug:
			message := []byte(fmt.Sprintf("%s\n%s", parentMessageID, userPrompt))
			claude.PostMessage(claude.GetConn(), message)
			broker.Serve(w, r, messageChan)
			return
		default:
			streamGenerated := sr.StreamBuilder(userID, data.ConversationID, parentMessageID, messageID, nextMessageID, userModel, broker, userPrompt, sr.MSG_STATUS_AUTO_MODE)
			if streamGenerated {
				broker.Serve(w, r, messageChan)
			}
			return
		}
	}
}
