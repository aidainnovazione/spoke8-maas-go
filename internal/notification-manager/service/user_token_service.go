package service

import (
	"context"
	"maas-go/internal/notification-manager/model"
	"maas-go/internal/notification-manager/repository"
)

type UserTokenService struct {
	repo *repository.Queries
}

func NewUserTokenService(repo *repository.Queries) *UserTokenService {
	return &UserTokenService{
		repo: repo,
	}
}

func (s *UserTokenService) CreateUserToken(
	ctx context.Context,
	userToken model.UserToken,
) (*model.UserToken, error) {
	dao := &repository.UserTokenDao{}
	if err := dao.FromModel(&userToken); err != nil {
		return nil, err
	}

	created, err := s.repo.CreateUserToken(ctx, repository.CreateUserTokenParams{
		User:     dao.User,
		Tenant:   dao.Tenant,
		Token:    dao.Token,
		Platform: dao.Platform,
	})
	if err != nil {
		return nil, err
	}

	createdDao := &repository.UserTokenDao{UserToken: created}
	return createdDao.ToModel()
}

func (s *UserTokenService) ListUserTokens(
	ctx context.Context,
	user, tenant string,
	limit int32,
) ([]model.UserToken, error) {

	rows, err := s.repo.ListUserTokens(ctx, repository.ListUserTokensParams{
		User:   user,
		Tenant: tenant,
		Limit:  limit,
	})
	if err != nil {
		return nil, err
	}

	result := make([]model.UserToken, 0, len(rows))
	for _, row := range rows {
		dao := &repository.UserTokenDao{UserToken: row}
		tk, err := dao.ToModel()
		if err != nil {
			continue
		}
		result = append(result, *tk)
	}
	return result, nil
}

func (s *UserTokenService) DeleteAllUserTokens(
	ctx context.Context,
	user, tenant string,
) error {
	return s.repo.DeleteAllUserTokens(ctx, repository.DeleteAllUserTokensParams{
		User:   user,
		Tenant: tenant,
	})
}

func (s *UserTokenService) DeleteUserToken(
	ctx context.Context,
	user, tenant, token string,
) error {
	return s.repo.DeleteUserToken(ctx, repository.DeleteUserTokenParams{
		User:   user,
		Tenant: tenant,
		Token:  token,
	})
}
