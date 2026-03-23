package model

import "time"

type Tenant struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	Domain           string    `json:"domain"`
	SubscriptionPlan string    `json:"subscription_plan"`
	CreatedAt        time.Time `json:"created_at"`
}

type User struct {
	ID           int64     `json:"id"`
	TenantID     *int64    `json:"tenant_id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
