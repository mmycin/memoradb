package internals

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

var srv *http.Server

// StartServer starts the HTTP server on a specified port (detached).
func StartServer(port int) {
	router := chi.NewRouter()

	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, MemoraDB!"))
	})

	srv = &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: router,
	}

	go func() {
		log.Printf("✅ MemoraDB server running at http://localhost:%d", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Server failed: %s\n", err)
		}
	}()
}

// StopServer gracefully shuts down the running server.
func StopServer() {
	if srv == nil {
		log.Println("⚠️ No server is running")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("❌ Server shutdown failed: %s", err)
	} else {
		log.Println("🛑 Server stopped gracefully.")
	}
	srv = nil // clear the reference
}
