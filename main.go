package main

import (
  "fmt"
  "log"
  "net/http"
  "net"
  "backend/config"
  "backend/routes"
  "backend/middleware"
  "github.com/joho/godotenv"
)

const PORT = config.env.PORT;

func main() {
  config.Load();
  fmt.Println("Server listening on port " + PORT)

  mux := http.NewServeMux()
  routes.RegisterAuthRoutes(mux)
  mux.HandleFunc("/", middleware.NotFoundHandler)

  server := &http.Server{
    Addr: ":" + PORT,
    Handler: mux,
    ConnState: func(conn net.Conn, state http.ConnState) {
      fmt.Printf("Connection: %s, State: %s\n", conn.RemoteAddr().String(), state.String())
    },
  }

  err := server.ListenAndServe();
  if err != nil {
    log.Fatal(err)
  }
}
