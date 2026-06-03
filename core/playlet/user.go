package playlet

import (
	"context"
	"database/sql"
	"mh_playlet_server/core/playlet/models"
	"mh_playlet_server/core/playlet/repositories"

	"github.com/redis/go-redis/v9"
)

type UserService struct {
	repository *repositories.UserRepository
	// providers  []interfaces.ProviderServiceInterface
}

func NewUserService(db *sql.DB, redis *redis.Client) *UserService {
	repository := repositories.NewUserRepository(db, redis)
	return &UserService{repository}
}

func (s *UserService) UserDetail(ctx context.Context, userId int64) (users models.User, err error) {
	users, err = s.repository.UserDetail(ctx, userId, false)
	return
}

func (s *UserService) UserAdd(ctx context.Context, user *models.User) (users models.User, err error) {
	users, err = s.repository.UserAdd(ctx, user, true)
	return
}

func (s *UserService) UserAdsSdk(ctx context.Context) (sdkAll []models.AdsPlatform, coinType map[string]map[int64][]int64, err error) {
	sdkAll, coinType, err = s.repository.UserAdsSdk(ctx, true)
	return
}
