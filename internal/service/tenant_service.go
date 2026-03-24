package service

import (
	"context"

	"iam/internal/model"
)

func RegisterTenant(ctx context.Context, tenantName, domain, username, email, password string) (int64, int64, error) {
	// 1. Buat Tenant Baru
	tenant := &model.Tenant{
		Name:             tenantName,
		Domain:           domain,
		SubscriptionPlan: "free",
	}

	tenantID, err := tenantRepo.CreateTenant(ctx, tenant)
	if err != nil {
		return 0, 0, err
	}

	// 2. Buat User Pertama sebagai Admin untuk Tenant tersebut
	userID, err := Register(ctx, username, email, password, tenantID)
	if err != nil {
		return tenantID, 0, err
	}

	return tenantID, userID, nil
}
