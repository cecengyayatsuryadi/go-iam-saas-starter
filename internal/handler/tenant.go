package handler

import (
	"encoding/json"
	"net/http"

	"iam/internal/service"

	"github.com/go-playground/validator/v10"
)

// Inisialisasi validator sekali saja
var validate = validator.New()

type TenantRegisterInput struct {
	TenantName string `json:"tenant_name" validate:"required,min=3"`
	Domain     string `json:"domain" validate:"required"`
	Username   string `json:"username" validate:"required,min=3"`
	Email      string `json:"email" validate:"required,email"`
	Password   string `json:"password" validate:"required,min=6"`
}

// RegisterTenantHandler handles tenant and admin registration
// @Summary Register a new tenant
// @Description Register a new tenant along with an admin user
// @Tags Tenant
// @Accept json
// @Produce json
// @Param input body TenantRegisterInput true "Tenant Registration Input"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {string} string "Bad Request"
// @Failure 500 {string} string "Internal Server Error"
// @Router /api/tenant/register [post]
func RegisterTenantHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input TenantRegisterInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// VALIDASI (DIBUTUHKAN)
	if err := validate.Struct(input); err != nil {
		http.Error(w, "Validation failed: "+err.Error(), http.StatusBadRequest)
		return
	}

	tenantID, userID, err := service.RegisterTenant(r.Context(), input.TenantName, input.Domain, input.Username, input.Email, input.Password)
	if err != nil {
		http.Error(w, "Registration failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":   "Tenant & Admin berhasil terdaftar",
		"tenant_id": tenantID,
		"user_id":   userID,
	})
}
