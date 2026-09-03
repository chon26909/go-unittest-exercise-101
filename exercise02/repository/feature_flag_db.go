package repository

import (
	"context"
)

type IFeatureFlagRepository interface {
	CanCreateUser(ctx context.Context) bool
}
