package web

import (
	"context"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

var (
	srv    *http.Server
	srvMux sync.RWMutex
)

//go:embed client/dist/*
var embeddedFiles embed.FS

// StartServer initializes and starts the HTTP server
func StartServer(port int) error {
	srvMux.Lock()
	defer srvMux.Unlock()

	if srv != nil {
		return fmt.Errorf("server is already running")
	}

	router := chi.NewRouter()

	// Add recovery middleware to handle panics
	router.Use(middleware.Recoverer)
	
	// Add request timeout middleware
	router.Use(middleware.Timeout(30 * time.Second))

	// CORS configuration
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Logger middleware
	router.Use(middleware.Logger)
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)

	// Prepare embedded filesystem
	distFS, err := fs.Sub(embeddedFiles, "client/dist")
	if err != nil {
		return fmt.Errorf("failed to load embedded dist folder: %w", err)
	}

	// Create custom file server with proper headers
	_ = createFileServer(distFS)

	// Debug route to see embedded files (remove in production)
	router.Get("/debug/files", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprintf(w, "=== Embedded Files in distFS ===\n")
		err := fs.WalkDir(distFS, ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				fmt.Fprintf(w, "Error walking %s: %v\n", path, err)
				return nil
			}
			if d.IsDir() {
				fmt.Fprintf(w, "[DIR]  %s/\n", path)
			} else {
				fmt.Fprintf(w, "[FILE] %s\n", path)
			}
			return nil
		})
		if err != nil {
			fmt.Fprintf(w, "Error: %v\n", err)
		}
	})

	// Serve static assets from /assets/*
	router.Handle("/assets/*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Remove /assets/ prefix to get the actual file path
		filePath := strings.TrimPrefix(r.URL.Path, "/assets/")
		
		log.Printf("🔍 Looking for asset: %s", filePath)
		
		// Try to open the file first
		file, err := distFS.Open(filePath)
		if err != nil {
			log.Printf("Asset not found: %s (error: %v)", filePath, err)
			
			// Try with assets/ prefix in case the build output includes it
			altPath := "assets/" + filePath
			file, err = distFS.Open(altPath)
			if err != nil {
				log.Printf("Asset not found with assets/ prefix: %s", altPath)
				http.Error(w, "File not found", http.StatusNotFound)
				return
			}
			log.Printf("Found asset with assets/ prefix: %s", altPath)
		} else {
			log.Printf("Found asset: %s", filePath)
		}
		defer file.Close()

		// Set proper content type before serving
		ext := filepath.Ext(filePath)
		switch ext {
		case ".css":
			w.Header().Set("Content-Type", "text/css")
		case ".js":
			w.Header().Set("Content-Type", "application/javascript")
		case ".png":
			w.Header().Set("Content-Type", "image/png")
		case ".jpg", ".jpeg":
			w.Header().Set("Content-Type", "image/jpeg")
		case ".svg":
			w.Header().Set("Content-Type", "image/svg+xml")
		case ".woff":
			w.Header().Set("Content-Type", "font/woff")
		case ".woff2":
			w.Header().Set("Content-Type", "font/woff2")
		case ".ico":
			w.Header().Set("Content-Type", "image/x-icon")
		case ".json":
			w.Header().Set("Content-Type", "application/json")
		default:
			// Let Go detect the content type
			w.Header().Del("Content-Type")
		}
		
		// Set cache headers for assets
		w.Header().Set("Cache-Control", "public, max-age=31536000") // 1 year
		
		// Serve the file content
		if seeker, ok := file.(io.ReadSeeker); ok {
			http.ServeContent(w, r, filePath, time.Now(), seeker)
		} else {
			io.Copy(w, file)
		}
	}))

	// Serve other static files with proper content types
	router.Get("/favicon.ico", serveStaticFile(distFS, "favicon.ico", "image/x-icon"))
	router.Get("/manifest.json", serveStaticFile(distFS, "manifest.json", "application/json"))
	router.Get("/robots.txt", serveStaticFile(distFS, "robots.txt", "text/plain"))

	// API routes
	router.Route("/api", func(r chi.Router) {
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"message": "Hello, MemoraDB!", "version": "1.0.0"}`))
		})
		
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status": "healthy", "timestamp": "` + time.Now().UTC().Format(time.RFC3339) + `"}`))
		})
	})

	// React fallback for client-side routing
	router.NotFound(func(w http.ResponseWriter, r *http.Request) {
		// Only serve index.html for non-API routes and non-asset requests
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/assets/") {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}

		serveIndexHTML(w, r, distFS)
	})

	srv = &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("✅ MemoraDB server starting at http://localhost:%d", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("Server failed to start: %v", err)
		}
	}()

	// Give the server a moment to start
	time.Sleep(100 * time.Millisecond)
	
	return nil
}

// StopServer gracefully shuts down the HTTP server
func StopServer() error {
	srvMux.Lock()
	defer srvMux.Unlock()

	if srv == nil {
		log.Println("⚠️  No server is running")
		return nil
	}

	log.Println("🛑 Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("❌ Server shutdown failed: %v", err)
		return fmt.Errorf("server shutdown failed: %w", err)
	}

	log.Println("✅ Server stopped gracefully")
	srv = nil
	return nil
}

// IsServerRunning checks if the server is currently running
func IsServerRunning() bool {
	srvMux.RLock()
	defer srvMux.RUnlock()
	return srv != nil
}

// createFileServer creates a file server with proper caching headers (unused now but kept for reference)
func createFileServer(fsys fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// This function is no longer used directly for /assets/* 
		// but kept for other static file serving
		w.Header().Set("Cache-Control", "public, max-age=3600") // 1 hour
		http.FileServer(http.FS(fsys)).ServeHTTP(w, r)
	})
}

// serveStaticFile serves a specific static file with proper content type
func serveStaticFile(fsys fs.FS, filename, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		file, err := fsys.Open(filename)
		if err != nil {
			http.Error(w, "File not found", http.StatusNotFound)
			return
		}
		defer file.Close()

		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "public, max-age=3600") // 1 hour

		if seeker, ok := file.(io.ReadSeeker); ok {
			http.ServeContent(w, r, filename, time.Now(), seeker)
		} else {
			io.Copy(w, file)
		}
	}
}

// serveIndexHTML serves the index.html file for React routing
func serveIndexHTML(w http.ResponseWriter, r *http.Request, fsys fs.FS) {
	file, err := fsys.Open("index.html")
	if err != nil {
		log.Printf("❌ Failed to open index.html: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	if seeker, ok := file.(io.ReadSeeker); ok {
		http.ServeContent(w, r, "index.html", time.Now(), seeker)
	} else {
		io.Copy(w, file)
	}
}