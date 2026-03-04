package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"shortify/internal/domain/urls"
	"shortify/internal/transport/http/response"

	"github.com/gorilla/mux"
)

type URLService interface {
	CreateShortURL(ctx context.Context, url urls.URL) (string, error)
	GetOriginalURL(ctx context.Context, shortCode string) (longURL string, err error)
}

func CreateURLHandler(service URLService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var u urls.URL
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		shortCode, err := service.CreateShortURL(r.Context(), u)
		if err != nil {
			http.Error(w, "Failed to create short URL", http.StatusInternalServerError)
			return
		}
		resp := map[string]string{"short_code": shortCode}
		response.Created(w, resp, "/url/shorten")
	}
}

func GetOriginalURLHandler(service URLService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		shortCode := vars["shortcode"]

		longURL, err := service.GetOriginalURL(r.Context(), shortCode)
		if err != nil {
			http.Error(w, "Short URL not found", http.StatusNotFound)
			return
		}
		resp := map[string]string{"long_url": longURL}
		response.OK(w, resp)
	}
}


func SetupURLHandlers(routes *mux.Router, urlService URLService) {
	r := routes.PathPrefix("/url").Subrouter()
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_ = urlService
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("url routes working"))
	})
	r.HandleFunc("/shorten", CreateURLHandler(urlService)).Methods(http.MethodPost)
}
