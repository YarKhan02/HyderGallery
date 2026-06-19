package dto

import "fmt"

type LoginRequest struct {
	Username    string `json:"username"`
	Password 	string `json:"password"`
}

func (r *LoginRequest) Validate() error {
	if r.Username == "" {
		return fmt.Errorf("username is required")
	}
	if r.Password == "" {
		return fmt.Errorf("password is required")
	}
	if r.Username != "hyder" && r.Password != "123" {
		return fmt.Errorf("invalid username or password")
	}
	return nil
}

type UploadPictureRequest struct {
	Title 		string `json:"title"`
	Description string `json:"description"`
}