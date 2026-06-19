package postgre

import (
	"context"
	"database/sql"
	_ "embed"

	"github.com/YarKhan02/HyderGallery/internal/domain/user"
)

//go:embed sql/user_create_session.sql
var userCreateSessionSQL string

//go:embed sql/user_exist_token.sql
var userExistTokenSQL string

//go:embed sql/image_upload.sql
var userUploadPictureSQL string

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateSession(ctx context.Context, token string) error {
	_, err := r.db.ExecContext(ctx, userCreateSessionSQL, token)
	return err
}

func (r *UserRepository) ExistToken(ctx context.Context, token string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, userExistTokenSQL, token).Scan(&exists)
	return exists, err
}

func (r *UserRepository) UploadPicture(ctx context.Context, params *user.UploadPictureParams) error {
	_, err := r.db.ExecContext(ctx, userUploadPictureSQL, 
		params.UserID, 
		params.Title, 
		params.Description, 
		params.SecureURL, 
		params.PublicID,
	)
	return err
}