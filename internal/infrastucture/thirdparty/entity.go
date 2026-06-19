package thirdparty

type UploadPictureResponse struct {
	SecureURL string `json:"secure_url"`
	PublicID  string `json:"public_id"`
}