package config

import (
  "os"
  "github.com/joho/godotenv"
  "backend/util"
  "time"
)

type Config struct {
  JWTAccessSecret       string
  JWTRefreshSecret      string
  AccessTokenExpiresIn  time.Duration
  RefreshTokenExpiresIn time.Duration
  Port                  string
}

var env Config;

func Load() {
  godotenv.Load();
  env = Config{
    JWTAccessSecret:       os.Getenv("JWT_ACCESS_SECRET"),
    JWTRefreshSecret:      os.Getenv("JWT_REFRESH_SECRET"),
    Port:                  os.Getenv("PORT"),
    AccessTokenExpiresIn:  util.DurationToMs(os.Getenv("ACCESS_TOKEN_EXPIRES_IN")),
    RefreshTokenExpiresIn: util.DurationToMs(os.Getenv("REFRESH_TOKEN_EXPIRES_IN")),
  };
}

