package user

import (
	"context"
	"mime/multipart"

	"github.com/YarKhan02/HyderGallery/internal/infrastucture/thirdparty"
	"github.com/YarKhan02/HyderGallery/internal/api/dto"

	"github.com/google/uuid"
)

type Service struct {
	repo Repository
	cld *thirdparty.Cloudinary
}

func NewUserService(repo Repository, cld *thirdparty.Cloudinary) *Service {
	return &Service{repo: repo, cld: cld}
}

func (s *Service) CreateSession(ctx context.Context) (string, error) {
	token := uuid.New().String()

	err := s.repo.CreateSession(ctx, token)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *Service) ExistToken(ctx context.Context, token string) (bool, error) {
	return s.repo.ExistToken(ctx, token)
}

func (s *Service) UploadPicture(ctx context.Context, file multipart.File, header *multipart.FileHeader, req dto.UploadPictureRequest) (*UploadPictureResponse, error) {
	result, err := s.cld.UploadPicture(ctx, file, header)
	if err != nil {
		return nil, err
	}

	user := "ead96fed-edd4-4fe2-9f48-d389a20ed7e2"

	params := &UploadPictureParams{
		UserID:      user,
		SecureURL:   result.SecureURL,
		PublicID:    result.PublicID,
		Title:       req.Title,
		Description: req.Description,
	}

	err = s.repo.UploadPicture(ctx, params)
	if err != nil {
		return nil, err
	}

	return &UploadPictureResponse{
		SecureURL: result.SecureURL,
		PublicID:  result.PublicID,
	}, nil
}