package handlers

import (
	"net/http"
)

func (h *handler) Hello(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write([]byte(`{"hello":"world"}`)); err != nil {
		return
	}
}
