package main

import (
	"fmt"
	"log"
	"net/http"

	"iam/internal/database"
	"iam/internal/handler"
	"iam/internal/middleware"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	database.InitDB()

	// --- PUBLIC ROUTES ---
	http.HandleFunc("/api/register", handler.RegisterHandler)
	http.HandleFunc("/api/login", handler.LoginHandler)
	http.HandleFunc("/api/tenant/register", handler.RegisterTenantHandler)

	// --- PROTECTED ROUTES (AUTHENTICATED ONLY) ---
	http.HandleFunc("/api/me", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value("user_id")
		fmt.Fprintf(w, "Halo User ID %v, kamu terautentikasi!", userID)
	}))

	// --- RBAC ROUTES (AUTHORIZED ONLY) ---
	// Hanya user yang punya permission 'iam:user_create' yang bisa akses
	http.HandleFunc("/api/admin/create-user", 
		middleware.AuthMiddleware(
			middleware.HasPermission("iam:user_create", func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, "Berhasil! Kamu punya izin untuk membuat user.")
			}),
		),
	)

	port := ":8080"
	fmt.Printf("🚀 IAM Server (Full RBAC) jalan di http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
