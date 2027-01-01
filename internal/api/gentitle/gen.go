package gentitle

import (
	"net/http"

	"github.com/soulteary/sparrow/internal/datatypes"
	"github.com/soulteary/sparrow/internal/server"
)

func GetTitle(w http.ResponseWriter, r *http.Request) {
	// tips: When the content is empty, do not update the page title
	server.WriteJSON(w, http.StatusOK, datatypes.GenTitle{Title: ""})
}
