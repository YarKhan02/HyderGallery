package user

type Session struct {
	Token string
}

type UploadPictureParams struct {
	UserID	  		string
	Title       	string
	Description 	string
	SecureURL    	string
	PublicID    	string
}

type UploadPictureResponse struct {
	SecureURL string
	PublicID  string
}