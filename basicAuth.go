package main

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
)

// Mocking for system authentication
var login = map[string]string{
	"admin": "password123",
}

func basicAuth(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || parts[0] != "Basic" {
			http.Error(w, "Malformed Authorization header", http.StatusBadRequest)
			return
		}

		decoded, err := base64.StdEncoding.DecodeString(parts[1])
		if err != nil {
			http.Error(w, "Invalid base64 encoding", http.StatusBadRequest)
			return
		}

		creds := strings.SplitN(string(decoded), ":", 2)
		if len(creds) != 2 {
			http.Error(w, "Invalid credentials format", http.StatusBadRequest)
			return
		}

		username, password := creds[0], creds[1]

		if storedPassword, ok := login[username]; ok && storedPassword == password {
			// Authentication successful, call the actual handler
			handler(w, r)
			return
		}

		// Authentication failed
		w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	}
}

func protectedHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "You are authenticated!")
}

func publicHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "This endpoint is public.")
}

func main() {
	http.HandleFunc("/protected", basicAuth(protectedHandler))
	http.HandleFunc("/public", publicHandler)

	fmt.Println("Server listening on :8000")
	http.ListenAndServe(":8000", nil)
}
