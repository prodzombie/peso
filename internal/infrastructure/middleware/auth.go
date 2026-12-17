package middleware

import (
	"context"
	"net/http"
	"strings"

	"peso/internal/application"
	"peso/internal/domain/user"
)

type ctxKey string

const (
	userCtxKey    ctxKey = "user"
	sessionCtxKey ctxKey = "session_token"
	CookieName    string = "peso_session"
)

func SessionMiddleware(authService *application.AuthService, homelab bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(cookieName(homelab))
			if err != nil || cookie.Value == "" {
				next.ServeHTTP(w, r)
				return
			}

			u, err := authService.ValidateSession(cookie.Value)
			if err != nil {
				SetSessionCookie(w, "", homelab)
				next.ServeHTTP(w, r)
				return
			}

			ctx := context.WithValue(r.Context(), userCtxKey, u)
			ctx = context.WithValue(ctx, sessionCtxKey, cookie.Value)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireOwner(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := UserFromContext(r.Context())
		if u == nil {
			if strings.Contains(r.Pattern, " /api/") {
				http.Error(w, "Authentication required", http.StatusUnauthorized)
				return
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id := r.PathValue("userID")
		if id == "" {
			id = r.FormValue("user_id")
		}
		if id != u.ID().String() {
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func UserFromContext(ctx context.Context) *user.User {
	u, ok := ctx.Value(userCtxKey).(*user.User)
	if !ok {
		return nil
	}
	return u
}

func SessionTokenFromContext(ctx context.Context) string {
	token, ok := ctx.Value(sessionCtxKey).(string)
	if !ok {
		return ""
	}
	return token
}

func cookieName(homelab bool) string {
	if homelab {
		return "__Host-" + CookieName
	}
	return CookieName
}

func SetSessionCookie(w http.ResponseWriter, token string, homelab bool) {
	age := 30 * 24 * 60 * 60
	if token == "" {
		age = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name: cookieName(homelab), Value: token, Path: "/", MaxAge: age,
		Secure: homelab, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}
