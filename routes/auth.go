package routes

import (
  "fmt"
  "net/http"
  "backend/middleware"
  "backend/util"
)

func RegisterAuthRoutes(mux *http.ServeMux) {
  mux.HandleFunc("POST /auth/login", loginHandler);
  mux.HandleFunc("POST /auth/register", registerHandler);
  mux.HandleFunc("GET /auth/me", middleware.Chain(
    meHandler, middleware.RequireAuth, // chains left to right like $ in haskell
  ));
  mux.HandleFunc("/auth", middleware.NotFoundHandler);
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
  var body struct {
    LoginType     string  `json:"loginType"     validate:"required,oneof=email phone"`
    Identifier    string  `json:"identifier"    validate:"required"`
    Password      string  `json:"password"      validate:"required"`
    TwoFactorCode *string `json:"twoFactorCode" validate:"omitempty,numeric,len=6"`
    RememberMe    *bool   `json:"rememberMe"    validate:"omitempty"`
  }

  if errors := middleware.ValidateBody(r, &body); errors != nil {
    util.ReturnFailWithData(w, http.StatusBadRequest, "Invalid credentials");
    return
  }

  util.AccessTokenCookie(w, "access123");
  util.RefreshTokenCookie(w, "refresh123");

  util.ReturnData(w, map[string]any{
    "userId": "uuid",
    "requires2FA": false,
  });
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
  fmt.Fprintf(w, "Register: %s\n", r.URL.Path);
}

func meHandler(w http.ResponseWriter, r *http.Request) {
  user := r.Context().Value("user").(middleware.AuthUser)
  util.ReturnData(w, map[string]any{
    "userId": user.UserId,
    "email": user.Email,
  });
}
