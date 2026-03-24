package middleware

import (
        "context"
        "fmt"
        "net/http"
        "os"

        "github.com/golang-jwt/jwt/v5"
        "github.com/rs/zerolog/log"
)

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
        return func(w http.ResponseWriter, r *http.Request) {
                tokenString := r.Header.Get("Authorization")
                if tokenString == "" {
                        http.Error(w, "Unauthorized", http.StatusUnauthorized)
                        return
                }

                jwtSecret := []byte(os.Getenv("JWT_SECRET"))
                token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
                        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                                return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
                        }
                        return jwtSecret, nil
                })

                if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
                        ctx := context.WithValue(r.Context(), "user_id", claims["user_id"])
                        next.ServeHTTP(w, r.WithContext(ctx))
                } else {
                        log.Error().Err(err).Msg("Invalid Token")
                        http.Error(w, "Invalid Token", http.StatusUnauthorized)
                }
        }
}
