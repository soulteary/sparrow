package api

import (
	"net/http"

	eb "github.com/soulteary/sparrow/components/event-broker"
	"github.com/soulteary/sparrow/internal/api/account"
	"github.com/soulteary/sparrow/internal/api/aip"
	"github.com/soulteary/sparrow/internal/api/conversation"
	"github.com/soulteary/sparrow/internal/api/conversations"
	"github.com/soulteary/sparrow/internal/api/gentitle"
	"github.com/soulteary/sparrow/internal/api/models"
	"github.com/soulteary/sparrow/internal/api/moderations"
	"github.com/soulteary/sparrow/internal/api/opengraph"
	"github.com/soulteary/sparrow/internal/api/pageconfig"
	"github.com/soulteary/sparrow/internal/api/settings"
	"github.com/soulteary/sparrow/internal/mock"
	"github.com/soulteary/sparrow/internal/server"
)

func Backend(mux *http.ServeMux, brokerPool *eb.BrokersPool) {
	// account
	mux.HandleFunc("GET /backend-api/accounts/check", account.AccountCheck)
	mux.HandleFunc("GET /backend-api/accounts/check/v4-2023-04-27", account.AccountTempCheck)
	mux.HandleFunc("POST /backend-api/accounts/data_export", account.DataExport)
	mux.HandleFunc("POST /backend-api/accounts/deactivate", account.Deactivate)
	mux.HandleFunc("GET /backend-api/settings/beta_features", settings.BetaFeatures)
	mux.HandleFunc("POST /backend-api/settings/beta_features", settings.BetaFeatures)
	mux.HandleFunc("GET /backend-api/user_system_messages", func(w http.ResponseWriter, r *http.Request) {
		server.WriteJSON(w, http.StatusNotFound, mock.GetMessageSystem2())
	})

	// model
	mux.HandleFunc("GET /backend-api/models", models.GetModels)
	// conversation
	mux.HandleFunc("POST /backend-api/moderations", moderations.GetModerations)
	mux.HandleFunc("POST /backend-api/conversation/gen_title/{$}", gentitle.GetTitle)
	mux.HandleFunc("POST /backend-api/conversation/gen_title/{uuid}", gentitle.GetTitle)
	mux.HandleFunc("GET /backend-api/conversation/{id}", conversation.GetConversationById)
	mux.HandleFunc("PATCH /backend-api/conversation/{id}", conversation.UpdateConversation)
	mux.HandleFunc("POST /backend-api/conversation", conversation.CreateConversation(brokerPool))
	mux.HandleFunc("GET /backend-api/conversations", conversations.GetConversationList)
	mux.HandleFunc("PATCH /backend-api/conversations", conversations.ClearConversationList)
	// The interface submission method used in the historical version is POST, which is temporarily reserved
	mux.HandleFunc("POST /backend-api/conversations", conversations.GetConversationList)
	// The page configuration interface prepared for the front end
	mux.HandleFunc("GET /backend-api/pageconfig", pageconfig.GetConfig)
	// AI Plugin
	mux.HandleFunc("GET /backend-api/aip/p", aip.GetAIP)
	// Misc
	mux.HandleFunc("GET /backend-api/opengraph/tags", opengraph.OpengraphTag)
}
