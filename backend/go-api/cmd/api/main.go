package main
import(
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"	
)

// healthHandler checks if the API is running and ready to handle requests
func healthHandler(w http.ResponseWriter, r *http.Request){
	// Set the response content type to JSON
	w.Header().Set("Content-Type", "application/json")
	// Return a JSON response with status "ok"
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// main starts the HTTP server on PORT 8080
func main() {
	// Get the port number from the evironment variable
	port:=os.Getenv("PORT")

	// Use port 8080 if no port is configured
	if port == "" {
		port = "8080"
	}

	// Create a new HTTP request router
	mux := http.NewServeMux()
	// Register the health check handler for GET /health
	mux.HandleFunc("GET /health", healthHandler)
	// Configure the HTTP server
	server := &http.Server{
		Addr: ":" + port, 					// Set the server port
		Handler: mux,						// Use the router to handle requests
		ReadHeaderTimeout: 5 * time.Second, // Limit time allowed to read request headers
	}

	// Log the server address when starting
	log.Printf("API listening on http://localhost:%s", port)
	// Start the server and exist if it fails
	log.Fatal(server.ListenAndServe())
}