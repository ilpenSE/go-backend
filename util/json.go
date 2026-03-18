package util

import (
  "net/http"
  "encoding/json"
)

type ApiResponse struct {
  Success bool   `json:"success"`
  Message string `json:"message,omitempty"`
  Error   string `json:"error,omitempty"`
  Data    any    `json:"data,omitempty"`
}

func WriteJSON(w http.ResponseWriter, status int, data any) {
  w.Header().Set("Content-Type", "application/json")
  w.WriteHeader(status)
  json.NewEncoder(w).Encode(data)
}

func ReadJSON(r *http.Request, dst any) error {
  return json.NewDecoder(r.Body).Decode(dst)
}

func ReturnSuccess(w http.ResponseWriter, message ...string) {
  res := ApiResponse{Success: true}
  if len(message) > 0 {
    res.Message = message[0]
  }
  WriteJSON(w, http.StatusOK, res)
}

func ReturnData(w http.ResponseWriter, data any) {
  WriteJSON(w, http.StatusOK, ApiResponse{Success: true, Data: data})
}

func ReturnDataWithStatus(w http.ResponseWriter, status int, data any, message ...string) {
  res := ApiResponse{Success: true, Data: data}
  if len(message) > 0 {
    res.Message = message[0]
  }
  WriteJSON(w, status, res)
}

func ReturnFail(w http.ResponseWriter, status int, error ...string) {
  res := ApiResponse{Success: false}
  if len(error) > 0 {
    res.Error = error[0]
  }
  WriteJSON(w, status, res)
}

func ReturnFailWithData(w http.ResponseWriter, status int, error string, data ...any) {
  res := ApiResponse{Success: false, Error: error}
  if len(data) > 0 {
    res.Data = data[0]
  }
  WriteJSON(w, status, res)
}
