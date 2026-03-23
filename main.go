package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

// --- STRUCTS ---

type User struct {
	ID           int64  `json:"id"`
	TenantID     *int64 `json:"tenant_id"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"` // Jangan pernah kirim hash ke JSON
}

type AuthResponse struct {
	Token   string `json:"token"`
	Message string `json:"message"`
}

var db *pgx.Conn
var jwtSecret = []byte("super-secret-key-iam") // PENTING: Pindahkan ke .env nanti

func main() {
	_ = godotenv.Load()
	initDB()
	defer db.Close(context.Background())

	// --- ROUTES ---
	http.HandleFunc("/api/register", registerHandler)
	http.HandleFunc("/api/login", loginHandler)
	http.HandleFunc("/api/me", authMiddleware(meHandler)) // Route yang dilindungi

	port := ":8080"
	fmt.Printf("🚀 IAM Security Server jalan di http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

// --- HANDLERS ---

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
		TenantID int64  `json:"tenant_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// 1. Hash Password (BEST PRACTICE)
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

	// 2. Simpan ke Database
	query := `INSERT INTO users (username, email, password_hash, tenant_id) VALUES ($1, $2, $3, $4) RETURNING id`
	var lastID int64
	err := db.QueryRow(context.Background(), query, input.Username, input.Email, string(hashedPassword), input.TenantID).Scan(&lastID)
	if err != nil {
		http.Error(w, "Gagal simpan user: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "User berhasil terdaftar", "id": fmt.Sprintf("%d", lastID)})
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	// 1. Cari User di DB
	var user User
	query := `SELECT id, email, password_hash, tenant_id FROM users WHERE email = $1`
	err := db.QueryRow(context.Background(), query, input.Email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.TenantID)
	if err != nil {
		http.Error(w, "User tidak ditemukan", http.StatusUnauthorized)
		return
	}

	// 2. Cek Password (BEST PRACTICE)
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password))
	if err != nil {
		http.Error(w, "Password salah", http.StatusUnauthorized)
		return
	}

	// 3. Generate JWT (BEST PRACTICE)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":   user.ID,
		"tenant_id": user.TenantID,
		"exp":       time.Now().Add(time.Hour * 24).Unix(), // Berlaku 24 jam
	})

	tokenString, _ := token.SignedString(jwtSecret)

	json.NewEncoder(w).Encode(AuthResponse{Token: tokenString, Message: "Login Berhasil"})
}

func meHandler(w http.ResponseWriter, r *http.Request) {
	// Contoh mengambil data user dari context (setelah lolos middleware)
	userID := r.Context().Value("user_id")
	json.NewEncoder(w).Encode(map[string]interface{}{"user_id": userID, "message": "Kamu terautentikasi!"})
}

// --- MIDDLEWARE ---

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenString := r.Header.Get("Authorization")
		if tokenString == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Validasi JWT
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			ctx := context.WithValue(r.Context(), "user_id", claims["user_id"])
			next.ServeHTTP(w, r.WithContext(ctx))
		} else {
			fmt.Println(err)
			http.Error(w, "Invalid Token", http.StatusUnauthorized)
		}
	}
}

// --- DATABASE INIT ---

func initDB() {
	dsn := fmt.Sprintf("postgres://%s:%s@localhost:5432/%s?sslmode=disable",
		os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))
	var err error
	db, err = pgx.Connect(context.Background(), dsn)
	if err != nil {
		log.Fatalf("Gagal konek ke database: %v", err)
	}
}
