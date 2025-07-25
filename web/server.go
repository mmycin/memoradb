package web

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	// "os"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

var srv *http.Server


func StartServer(port int) {
    router := chi.NewRouter()

    router.Use(cors.Handler(cors.Options{
        AllowedOrigins:   []string{"*"},
        AllowedMethods:   []string{"GET", "PUT", "POST", "DELETE", "HEAD", "OPTIONS"},
        AllowedHeaders:   []string{"User-Agent", "Content-Type", "Accept", "Accept-Encoding", "Accept-Language", "Cache-Control", "Connection", "DNT", "Host", "Origin", "Pragma", "Referer"},
        ExposedHeaders:   []string{"Link"},
        AllowCredentials: true,
        MaxAge:           300,
    }))
    router.Use(middleware.Logger)

    staticDir := "./web/client/dist"

    // Custom FileServer to ensure correct MIME types
    fileServer := http.FileServer(http.Dir(staticDir))
    router.Handle("/assets/*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Strip /assets/ prefix and clean the path
        filePath := filepath.Join(staticDir, "assets", filepath.Clean(strings.TrimPrefix(r.URL.Path, "/assets")))
        if _, err := os.Stat(filePath); os.IsNotExist(err) {
            http.NotFound(w, r)
            return
        }

        // Set MIME type explicitly for CSS and JS files
        ext := filepath.Ext(filePath)
        switch ext {
        case ".css":
            w.Header().Set("Content-Type", "text/css")
        case ".js":
            w.Header().Set("Content-Type", "application/javascript")
        }
        http.ServeFile(w, r, filePath)
    }))

    // Serve other static files (e.g., favicon.ico, manifest.json)
    router.Handle("/favicon.ico", fileServer)
    router.Handle("/manifest.json", fileServer)

    // API route example
    router.Get("/api", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Hello, MemoraDB!"))
    })

    // Fallback to index.html for React Router
    router.Handle("/*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        filePath := filepath.Join(staticDir, "index.html")
        if _, err := os.Stat(filePath); os.IsNotExist(err) {
            http.Error(w, "index.html not found", http.StatusNotFound)
            return
        }
        w.Header().Set("Content-Type", "text/html")
        http.ServeFile(w, r, filePath)
    }))

    srv := &http.Server{
        Addr:    fmt.Sprintf(":%d", port),
        Handler: router,
    }

    go func() {
        log.Printf("✅ MemoraDB server running at http://localhost:%d", port)
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("Server failed: %s\n", err)
        }
    }()
}

func StopServer() {
	if srv == nil {
		log.Println("⚠️ No server is running")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown failed: %s", err)
	} else {
		log.Println("Server stopped gracefully.")
	}
	srv = nil
}
