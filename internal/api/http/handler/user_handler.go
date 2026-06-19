package handler

import (
	"encoding/json"
	"net/http"

	"github.com/YarKhan02/HyderGallery/internal/api/dto"
	"github.com/YarKhan02/HyderGallery/internal/domain/user"
)

type UserHandler struct {
	userSvc *user.Service
}

func NewUserHandler(userSvc *user.Service) *UserHandler {
	return &UserHandler{userSvc: userSvc}
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request ")
		return
	}

	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	token, err := h.userSvc.CreateSession(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create session")
		return
	}

	http.SetCookie(w, &http.Cookie {
		Name: 		"session",
		Value: 		token,
		HttpOnly: 	true,
		Secure: 	true,
		SameSite: 	http.SameSiteLaxMode,
		Path: 		"/",
		MaxAge: 	60 * 60 * 24 * 7,
	})

	writeJSON(w, http.StatusOK, &dto.TokenResponse{
		AccessToken: 	token,
		ExpiresIn: 		60 * 60 * 24 * 7,
	})
}

func (h *UserHandler) UploadPicture(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(1 << 20)

	file, header, err := r.FormFile("image")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid file")
		return
	}
	defer file.Close()

	var req dto.UploadPictureRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}

	output, err := h.userSvc.UploadPicture(r.Context(), file, header, req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to upload picture")
		return
	}

	writeJSON(w, http.StatusOK, &dto.UploadPictureResponse{
		SecureURL: output.SecureURL,
		PublicID:  output.PublicID,
	})
}