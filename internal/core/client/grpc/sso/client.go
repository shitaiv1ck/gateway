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
	authClient    ssov1.AuthClient
	accountClient ssov1.AccountClient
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
		ClientConn:    conn,
		authClient:    ssov1.NewAuthClient(conn),
		accountClient: ssov1.NewAccountClient(conn),
	}, nil
}

func (c *SsoClient) Register(ctx context.Context, email string, password string) (int, error) {
	req := &ssov1.RegisterRequest{Email: email, Password: password}

	resp, err := c.authClient.Register(ctx, req)
	if err != nil {
		return -1, getError(err)
	}

	return int(resp.GetUserId()), nil
}

func (c *SsoClient) Login(ctx context.Context, email string, password string, appID int) (domain.Session, error) {
	req := &ssov1.LoginRequest{
		Email:    email,
		Password: password,
		AppId:    int32(appID),
	}

	resp, err := c.authClient.Login(ctx, req)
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
	req := &ssov1.RefreshRequest{
		RefreshToken: refreshToken,
		AppId:        int32(appID),
	}

	resp, err := c.authClient.Refresh(ctx, req)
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
	req := &ssov1.LogoutRequest{
		RefreshToken: refreshToken,
		AccessToken:  accessToken,
	}

	_, err := c.authClient.Logout(ctx, req)
	if err != nil {
		return getError(err)
	}

	return nil
}

func (c *SsoClient) ChangePassword(ctx context.Context, userID int, oldPassword string, newPassword string) error {
	req := &ssov1.PasswordRequest{
		UserId:      int64(userID),
		OldPassword: oldPassword,
		NewPassword: newPassword,
	}

	_, err := c.accountClient.ChangePassword(ctx, req)
	if err != nil {
		return getError(err)
	}

	return nil
}

func (c *SsoClient) ChangeEmail(ctx context.Context, userID int, password string, newEmail string) error {
	req := &ssov1.EmailRequest{
		UserId:   int64(userID),
		Password: password,
		NewEmail: newEmail,
	}

	_, err := c.accountClient.ChangeEmail(ctx, req)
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
