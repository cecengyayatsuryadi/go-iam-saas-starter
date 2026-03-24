// @title IAM API
// @version 1.0
// @description Identity and Access Management System API
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /
package main

import (
        "context"
        "fmt"
        "net/http"
        "os"
        "os/signal"
        "syscall"
        "time"

        _ "iam/docs"
        "iam/internal/config"
        "iam/internal/database"
        "iam/internal/handler"
        "iam/internal/middleware"

        httpSwagger "github.com/swaggo/http-swagger"
        "github.com/joho/godotenv"
        "github.com/rs/zerolog/log"
)

func main() {
        _ = godotenv.Load()
        config.InitLogger()
        database.InitDB()

        mux := http.NewServeMux()
        mux.Handle("/swagger/", httpSwagger.WrapHandler)
        mux.HandleFunc("/api/register", handler.RegisterHandler)
        mux.HandleFunc("/api/login", handler.LoginHandler)
        mux.HandleFunc("/api/refresh", handler.RefreshHandler)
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

        server := &http.Server{
                Addr:    ":8080",
                Handler: mux,
        }

        stop := make(chan os.Signal, 1)
        signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

        go func() {
                log.Info().Msgf("starting iam server on http://localhost%s", server.Addr)
                if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
                        log.Fatal().Err(err).Msg("failed to start server")
                }
        }()

        <-stop
        log.Info().Msg("shutting down server gracefully...")

        ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()

        if err := server.Shutdown(ctx); err != nil {
                log.Error().Err(err).Msg("server shutdown failed")
        }

        if database.Pool != nil {
                database.Pool.Close()
                log.Info().Msg("database connection pool closed")
        }

        log.Info().Msg("server stopped successfully")
}
