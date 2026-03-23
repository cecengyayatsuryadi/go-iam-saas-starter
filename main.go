package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

// Struct untuk Response JSON
type Response struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
}

func main() {
	// 1. Load .env & Database (sama seperti sebelumnya)
	_ = godotenv.Load()
	dsn := fmt.Sprintf("postgres://%s:%s@localhost:5432/%s?sslmode=disable",
		os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))

	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		log.Fatalf("Gagal konek ke database: %v", err)
	}
	defer conn.Close(context.Background())

	// 2. Setup Route / API
	http.HandleFunc("/api/hello", func(w http.ResponseWriter, r *http.Request) {
		// --- PENTING: Setup CORS supaya Frontend bisa akses ---
		w.Header().Set("Access-Control-Allow-Origin", "*") // Izinkan semua domain (untuk dev)
		w.Header().Set("Content-Type", "application/json")

		res := Response{
			Message: "Halo dari Go Backend! Koneksi DB aman.",
			Status:  200,
		}
		json.NewEncoder(w).Encode(res)
	})

	// 3. Jalankan Server
	port := ":8080"
	fmt.Printf("🚀 Server Go jalan di http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
