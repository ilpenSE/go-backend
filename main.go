package main

import (
  "fmt"
  "log"
  "net/http"
  "net"
  "backend/config"
  "backend/routes"
  "backend/middleware"
)

func main() {
  config.Load();

  mux := http.NewServeMux()
  routes.RegisterAuthRoutes(mux)
  mux.HandleFunc("/", middleware.NotFoundHandler)

  server := &http.Server{
    Addr: ":" + config.Env.Port,
    Handler: mux,
    ConnState: func(conn net.Conn, state http.ConnState) {
      fmt.Printf("Connection: %s, State: %s\n", conn.RemoteAddr().String(), state.String())
    },
  }
  fmt.Println("Server listening on port " + config.Env.Port);

  err := server.ListenAndServe();
  if err != nil {
    log.Fatal(err)
  }
}
