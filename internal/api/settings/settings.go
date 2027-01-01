package settings

import (
	"net/http"

	"github.com/soulteary/sparrow/internal/datatypes"
	"github.com/soulteary/sparrow/internal/define"
	"github.com/soulteary/sparrow/internal/server"
)

func BetaFeatures(w http.ResponseWriter, r *http.Request) {
	features := datatypes.BetaFeatures{
		Browsing:        false,
		CodeInterpreter: false,
		Plugins:         false,
		ChatPreferences: false,
	}

	if define.ENABLE_PLUGIN {
		features.Plugins = true
	}

	if define.ENABLE_PLUGIN_BROWSING {
		features.Browsing = true
	}

	if define.ENABLE_PLUGIN_CODE_INTERPRETER {
		features.CodeInterpreter = true
	}

	if define.ENABLE_CHAT_PREFERENCES {
		features.ChatPreferences = true
	}

	server.WriteJSON(w, http.StatusOK, features)
}
