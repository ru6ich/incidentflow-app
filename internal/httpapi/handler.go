package httpapi

import (
	"encoding/json"
	"net/http"
)

type healthResponse struct {
	Status string `json:"status"`
}

// NewHandler создаёт HTTP-обработчик приложения.
func NewHandler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handleHealth)

	return mux
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	response := healthResponse{
		Status: "ok",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		// На этом этапе заголовки ответа уже отправлены.
		// Позже добавим централизованный logger и обработку ошибок.
		return
	}
}
