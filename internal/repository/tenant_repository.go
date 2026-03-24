package repository

import (
	"context"
	"iam/internal/database"
	"iam/internal/model"
)

func CreateTenant(ctx context.Context, tenant *model.Tenant) (int64, error) {
	query := `INSERT INTO tenants (name, domain, subscription_plan) 
	          VALUES ($1, $2, $3) RETURNING id`
	var id int64
	err := database.Pool.QueryRow(ctx, query, tenant.Name, tenant.Domain, tenant.SubscriptionPlan).Scan(&id)
	return id, err
}
