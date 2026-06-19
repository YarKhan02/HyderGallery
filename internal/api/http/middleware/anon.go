package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

type key string

const anonKey key = "anon_user_id";

func AnonymousUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("anon_user_id")

		var id string

		if err != nil || cookie.Value == "" {
			id = uuid.New().String()

			http.SetCookie(w, &http.Cookie{
				Name: 		"anon_user_id",
				Value: 		id,
				Path: 		"/",
				HttpOnly: 	true,
				SameSite: 	http.SameSiteLaxMode,
				MaxAge: 	60 * 60 * 24 * 365 * 10,
			})
		} else {
			id  = cookie.Value
		}

		ctx := r.Context()
		ctx = contextWithAnonID(ctx, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	}) 
}

func contextWithAnonID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, anonKey, id)
}

func GetAnonID(r *http.Request) string {
	id, _ := r.Context().Value(anonKey).(string)
	return id
}