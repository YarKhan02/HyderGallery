package dto

type ErrorResponse struct {
	Error string `json:"error"`
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

type UploadPictureResponse struct {
	SecureURL string `json:"secure_url"`
	PublicID  string `json:"public_id"`
}