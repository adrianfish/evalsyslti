package main

import (
    "log"
    "io"
    "net/http"
    
    "github.com/adrianfish/evalsys/lti"
)

func main() {
    // Initialize storage (implement this based on your database)
    storage := NewYourRegistrationStorage()
    
    // Create handlers
    regHandler := lti.NewRegistrationHandler(
        "https://yourtool.com",
        "https://yourtool.com/.well-known/jwks.json",
        storage,
    )
    
    jwksHandler := lti.NewJWKSHandler(
        "keys/public.key",
        "your-key-id-2024",
    )
    
    // Register routes
	http.HandleFunc("/", func (w http.ResponseWriter,  r  *http.Request) {
		io.WriteString(w, "<html><body>EVALSYS</body></html>\n")
	})

    http.HandleFunc("/lti/register", regHandler.HandleDynamicRegistration)
    http.Handle("/.well-known/jwks.json", jwksHandler)
    
    log.Println("Server starting on :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
