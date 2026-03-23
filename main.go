package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"iam/internal/database"
	"iam/internal/handler"
	"iam/internal/middleware"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	database.InitDB()

	// --- ROUTES ---
	mux := http.NewServeMux()
	mux.HandleFunc("/api/register", handler.RegisterHandler)
	mux.HandleFunc("/api/login", handler.LoginHandler)
	mux.HandleFunc("/api/tenant/register", handler.RegisterTenantHandler)

	mux.HandleFunc("/api/me", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value("user_id")
		fmt.Fprintf(w, "Halo User ID %v, kamu terautentikasi!", userID)
	}))

	mux.HandleFunc("/api/admin/create-user",
		middleware.AuthMiddleware(
			middleware.HasPermission("iam:user_create", func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, "Berhasil! Kamu punya izin untuk membuat user.")
			}),
		),
	)

	// --- SERVER SETUP ---
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Channel untuk menangkap sinyal stop (Ctrl+C, SIGTERM)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Jalankan server di goroutine agar tidak mem-block main thread
	go func() {
		fmt.Printf("🚀 IAM Server (Structured & Graceful) jalan di http://localhost%s\n", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Gagal menjalankan server: %v", err)
		}
	}()

	// --- GRACEFUL SHUTDOWN LOGIC ---
	<-stop // Tunggu sinyal stop datang
	fmt.Println("\n⚠️ Mematikan server secara perlahan...")

	// Beri waktu 5 detik untuk menyelesaikan request yang masih berjalan
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Gagal mematikan server: %v", err)
	}

	// Tutup koneksi database dengan rapi
	if database.Conn != nil {
		database.Conn.Close(context.Background())
		fmt.Println("🔌 Koneksi Database ditutup.")
	}

	fmt.Println("✅ Server sudah berhenti dengan aman.")
}
