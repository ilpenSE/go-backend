package middleware

import (
  "net/http"
)

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
  http.Error(w, "Route not found: " + r.Method + " " + r.URL.Path, http.StatusNotFound);
}
