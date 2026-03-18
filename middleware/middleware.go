package middleware

import (
  "github.com/go-playground/validator/v10"
  "net/http"
  "backend/util"
)

type Middleware func(http.HandlerFunc) http.HandlerFunc
var validate = validator.New()

func Chain(h http.HandlerFunc, middlewares ...Middleware) http.HandlerFunc {
  for i := len(middlewares) - 1; i >= 0; i-- {
    h = middlewares[i](h)
  }
  return h
}

func ValidateBody(r *http.Request, dst any) map[string]string {
  if err := util.ReadJSON(r, dst); err != nil {
    return map[string]string{"body": "invalid json"}
  }

  err := validate.Struct(dst)
  if err == nil {
    return nil
  }

  errors := map[string]string{}
  for _, e := range err.(validator.ValidationErrors) {
    errors[e.Field()] = e.Tag()
  }
  return errors
}
