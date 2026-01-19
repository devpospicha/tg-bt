package middleware

import (
	"encoding/json"
	"log"
	"net/http"
	"telegram-service/utils"
)

func LoggingMiddleware_(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		utils.LoggerRequest(r.Body, r.URL.Path, "Request")
		var req interface{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			utils.ErrorLog(err.Error(), "Invalid request body")
		}
		utils.InfoLog(req, "Request Body")

		next.ServeHTTP(w, r) // Call the next handler
	})
}
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Log request details
		log.Printf("Request received: Method=%s, URL=%s, Content-Type=%s", r.Method, r.URL.Path, r.Header.Get("Content-Type"))

		if err := r.ParseForm(); err != nil {
			log.Printf("Error parsing form data: %v", err)
		}
		if len(r.Form) > 0 {
			log.Printf("Form Data: %v", r.Form)
		}

		// Call the next handler in the chain
		next.ServeHTTP(w, r)
	})
}
