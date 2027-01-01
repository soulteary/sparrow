package account

import (
	"encoding/json"
	"net/http"

	"github.com/soulteary/sparrow/internal/mock"
)

func DataExport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.Encode(mock.DataExport())
}
