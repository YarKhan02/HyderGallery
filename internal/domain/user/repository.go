package user

import "context"

type Repository interface {
	CreateSession(ctx context.Context, token string) error
	ExistToken(ctx context.Context, token string) (bool, error)
	UploadPicture(ctx context.Context, params *UploadPictureParams) error
}