package middleware

import (
        "fmt"
        "net/http"

        "iam/internal/repository"
)

func HasPermission(permissionName string, next http.HandlerFunc) http.HandlerFunc {
        return func(w http.ResponseWriter, r *http.Request) {
                // 1. Ambil User ID dari Context (sudah diset oleh AuthMiddleware)
                userIDRaw := r.Context().Value("user_id")
                if userIDRaw == nil {
                        http.Error(w, "Unauthorized: No user session", http.StatusUnauthorized)
                        return
                }

                // Konversi ke int64 secara aman
                userIDFloat, ok := userIDRaw.(float64)
                if !ok {
                        http.Error(w, "Forbidden: Invalid user session data", http.StatusForbidden)
                        return
                }
                userID := int64(userIDFloat)

                // 2. Cek Permissions di Database
                permissions, err := repository.GetUserPermissions(r.Context(), userID)
                if err != nil {
                        http.Error(w, "Error fetching permissions", http.StatusInternalServerError)
                        return
                }

                // 3. Cek apakah permission yang diminta ada di daftar user
                hasAccess := false
                for _, p := range permissions {
                        if p == permissionName {
                                hasAccess = true
                                break
                        }
                }

                if !hasAccess {
                        http.Error(w, fmt.Sprintf("Forbidden: Missing permission [%s]", permissionName), http.StatusForbidden)
                        return
                }

                // 4. Lanjutkan jika punya akses
                next.ServeHTTP(w, r)
        }
}
