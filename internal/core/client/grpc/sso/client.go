package ssogrpc

import (
	"context"
	"fmt"
	"time"

	"github.com/shitaiv1ck/gateway/internal/core/domain"
	errs "github.com/shitaiv1ck/gateway/internal/core/errors"
	ssov1 "github.com/shitaiv1ck/protos/gen/go/sso"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type SsoClient struct {
	*grpc.ClientConn
}

func NewSsoClient(config Config) (*SsoClient, error) {
	conn, err := grpc.NewClient(
		config.Addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &SsoClient{
		ClientConn: conn,
	}, nil
}

func (c *SsoClient) Register(ctx context.Context, email string, password string) (int, error) {
	authClient := ssov1.NewAuthClient(c.ClientConn)

	req := &ssov1.RegisterRequest{Email: email, Password: password}

	resp, err := authClient.Register(ctx, req)
	if err != nil {
		return -1, getError(err)
	}

	return int(resp.GetUserId()), nil
}

func (c *SsoClient) Login(ctx context.Context, email string, password string, appID int) (domain.Session, error) {
	authClient := ssov1.NewAuthClient(c.ClientConn)

	req := &ssov1.LoginRequest{
		Email:    email,
		Password: password,
		AppId:    int32(appID),
	}

	resp, err := authClient.Login(ctx, req)
	if err != nil {
		return domain.Session{}, getError(err)
	}

	return domain.Session{
		AccessToken:  resp.GetAccessToken(),
		RefreshToken: resp.GetRefreshToken(),
		TTL:          time.Duration(resp.SessionTtl.GetSeconds() * int64(time.Second)),
	}, nil
}

func (c *SsoClient) Refresh(ctx context.Context, refreshToken string, appID int) (domain.Session, error) {
	authCLient := ssov1.NewAuthClient(c.ClientConn)

	req := &ssov1.RefreshRequest{
		RefreshToken: refreshToken,
		AppId:        int32(appID),
	}

	resp, err := authCLient.Refresh(ctx, req)
	if err != nil {
		return domain.Session{}, getError(err)
	}

	return domain.Session{
		AccessToken:  resp.GetAccessToken(),
		RefreshToken: resp.GetRefreshToken(),
		TTL:          time.Duration(resp.SessionTtl.GetSeconds() * int64(time.Second)),
	}, nil
}

func (c *SsoClient) Logout(ctx context.Context, refreshToken string, accessToken string) error {
	authClient := ssov1.NewAuthClient(c.ClientConn)

	req := &ssov1.LogoutRequest{
		RefreshToken: refreshToken,
		AccessToken:  accessToken,
	}

	_, err := authClient.Logout(ctx, req)
	if err != nil {
		return getError(err)
	}

	return nil
}

func getError(err error) error {
	respStatus := status.Convert(err)

	switch respStatus.Code() {
	case codes.Unavailable:
		return fmt.Errorf("%s: %w", respStatus.Message(), errs.ErrInternal)
	case codes.Internal:
		return fmt.Errorf("%s: %w", respStatus.Message(), errs.ErrInternal)
	case codes.InvalidArgument:
		return fmt.Errorf("%s: %w", respStatus.Message(), errs.ErrInvalidArg)
	case codes.AlreadyExists:
		return fmt.Errorf("%s: %w", respStatus.Message(), errs.ErrAlreadyExists)
	case codes.Unauthenticated:
		return fmt.Errorf("%s: %w", respStatus.Message(), errs.ErrUnauth)
	case codes.NotFound:
		return fmt.Errorf("%s: %w", respStatus.Message(), errs.ErrNotFound)
	default:
		return err
	}
}
