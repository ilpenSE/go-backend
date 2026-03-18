package middleware

import (
  "net/http"
  "context"
  "backend/util"
)

type AuthUser struct {
  UserId string
  Email string
}

func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
  return func(w http.ResponseWriter, r *http.Request) {
    cookie, err := r.Cookie("accessToken")
    if err != nil || cookie.Value == "" {
      util.ReturnFail(w, http.StatusUnauthorized, "Invalid or expired token")
      return
    }
    claims, err := util.ParseJWT(cookie.Value, util.JWTType.AccessToken);
    if err != nil {
      util.ReturnFail(w, http.StatusUnauthorized, "Invalid or expired token")
      return
    }
    user := AuthUser{
      UserId: claims["userId"].(string),
      Email:  claims["email"].(string),
    }
    ctx := context.WithValue(r.Context(), "user", user)
    next(w, r.WithContext(ctx))
  }
}

