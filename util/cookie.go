package util

import (
  "net/http"
  "backend/config"
)

func AccessTokenCookie(w http.ResponseWriter, token string) {
  http.SetCookie(w, &http.Cookie{
    Name:     "accessToken",
    Value:    token,
    HttpOnly: true,
    Secure:   false,
    SameSite: http.SameSiteLaxMode,
    Path:     "/",
    MaxAge:   config.env.AcccessTokenExpiresIn.Seconds()
  })
}

func RefreshTokenCookie(w http.ResponseWriter, token string) {
  http.SetCookie(w, &http.Cookie{
    Name:     "refreshToken",
    Value:    token,
    HttpOnly: true,
    Secure:   false,
    SameSite: http.SameSiteLaxMode,
    Path:     "/",
    MaxAge:   config.env.RefreshTokenExpiresIn.Seconds()
  })
}
