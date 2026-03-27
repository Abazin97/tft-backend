package v1

import (
	"context"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const userCtxKey = "wishlist_id"

func UserIdentity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("auth_token")
		if err != nil {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
			return
		}

		tokenStr := cookie.Value
		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			return []byte("super-secret-key-123"), nil
		})
		if err != nil {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
			return
		}

		ctx := context.WithValue(r.Context(), userCtxKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func WishlistSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		var wishlistID string
		cookie, err := r.Cookie("wishlist_id")
		if err != nil || cookie.Value == "" {
			wishlistID = uuid.New().String()

			http.SetCookie(w, &http.Cookie{
				Name:     "wishlist_id",
				Value:    wishlistID,
				Path:     "/",
				HttpOnly: true,
				MaxAge:   60 * 60 * 24 * 30,
				Secure:   os.Getenv("WISHLIST_SECURE") == "true",
				SameSite: http.SameSiteLaxMode,
			})
		} else {
			wishlistID = cookie.Value
		}

		ctx := context.WithValue(r.Context(), userCtxKey, wishlistID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
