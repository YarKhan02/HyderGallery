package thirdparty

import (
	"context"
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

type Cloudinary struct {
	Client *cloudinary.Cloudinary
}

func NewCloudinary(cloudName, apiKey, apiSecret string) (*Cloudinary, error) {
	cld, err := cloudinary.NewFromParams(
		cloudName, 
		apiKey, 
		apiSecret,
	)

	if err != nil {
		return nil, err
	}

	return &Cloudinary{Client: cld}, nil
}

func (c *Cloudinary) UploadPicture(ctx context.Context, file multipart.File, header *multipart.FileHeader) (*UploadPictureResponse, error) {
	publicID := strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename))
	
	uploadParams := uploader.UploadParams{
		PublicID:       publicID,
		Folder:         "hydergallery",
		ResourceType:   "image",
	}

	result, err := c.Client.Upload.Upload(ctx, file, uploadParams)
	if err != nil {
		return nil, err
	}

	return &UploadPictureResponse{
		SecureURL: result.SecureURL,
		PublicID:  result.PublicID,
	}, nil
}