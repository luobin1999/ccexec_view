package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/ccexec_view/server/db"
	"github.com/ccexec_view/server/handler"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	// Read configuration from environment
	port := os.Getenv("CCEXEC_PORT")
	if port == "" {
		port = "9090"
	}

	devMode := os.Getenv("CCEXEC_DEV") == "true"

	retentionHoursStr := os.Getenv("CCEXEC_RETENTION_HOURS")
	retentionHours, err := strconv.ParseInt(retentionHoursStr, 10, 64)
	if err != nil {
		retentionHours = 24
	}

	// Initialize database
	sqlDB := db.InitDB()
	defer func() {
		if err := sqlDB.Close(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}()

	// Cleanup old sessions on startup
	deleted, err := db.CleanupOldSessions(sqlDB, retentionHours)
	if err != nil {
		log.Printf("Warning: failed to cleanup old sessions on startup: %v", err)
	} else if deleted > 0 {
		log.Printf("Cleaned up %d old sessions on startup", deleted)
	}

	// Create router
	r := handler.SetupRouter(sqlDB, devMode, middleware.Logger)

	// Start background goroutine for idle session detection
	go idleDetectionLoop(sqlDB)

	// Configure HTTP server
	addr := ":" + port
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		mode := "production"
		if devMode {
			mode = "development (proxying to Vite at localhost:5173)"
		}
		log.Printf("Claude Execution View server starting on %s [%s mode]", addr, mode)
		log.Printf("Data directory: %s/.ccexec_view/", homeDir())
		log.Printf("Session retention: %d hours", retentionHours)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("Received signal %v, shutting down gracefully...", sig)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}

func homeDir() string {
	dir, err := os.UserHomeDir()
	if err != nil {
		return "<unknown>"
	}
	return dir
}

// idleDetectionLoop periodically checks for idle sessions.
func idleDetectionLoop(sqlDB *sql.DB) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		// Mark sessions idle after 5 minutes of no activity
		marked, err := db.MarkIdleSessions(sqlDB, 300)
		if err != nil {
			log.Printf("Idle detection error: %v", err)
		} else if marked > 0 {
			log.Printf("Marked %d session(s) as idle", marked)
		}
	}
}
