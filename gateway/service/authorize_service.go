package service

import (
	"context"
	"gateway/datasource"
	"log"

	"github.com/redis/go-redis/v9"
)

type AuthorizeService struct {
	Redis          *redis.Client
	UserDataSource datasource.UserDataSource
}

func NewAuthorizeService(redis *redis.Client, userDataSource datasource.UserDataSource) *AuthorizeService {
	return &AuthorizeService{
		Redis:          redis,
		UserDataSource: userDataSource,
	}
}

func (a *AuthorizeService) GetPermissions(ctx context.Context, userId string) ([]string, error) {
	log.Println("AuthorizeService: GetPermissions called", userId)
	permissions, err := a.UserDataSource.GetUserPermissions(ctx, userId)
	if err != nil {
		return nil, err
	}
	return permissions, nil
}
