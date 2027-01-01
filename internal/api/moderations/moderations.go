package moderations

import (
	"net/http"

	"github.com/soulteary/sparrow/internal/datatypes"
	"github.com/soulteary/sparrow/internal/define"
	"github.com/soulteary/sparrow/internal/server"
)

func GetModerations(w http.ResponseWriter, r *http.Request) {
	server.WriteJSON(w, http.StatusOK, datatypes.Moderations{
		Flagged:      false, // maybe
		Blocked:      false, // must be
		ModerationID: "modr-" + define.GenerateRandomString(29),
	})
}
