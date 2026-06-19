package middleware

import (
	"net/http"

	"github.com/YarKhan02/HyderGallery/internal/domain/user"
)

func AdminOnly(user *user.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("session")
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			exists, err := user.ExistToken(r.Context(), cookie.Value)
			if err != nil || !exists {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
