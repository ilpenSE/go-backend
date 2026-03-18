package config

import (
  "os"
  "github.com/joho/godotenv"
  "time"
  "regexp"
  "strconv"
)

type Config struct {
  JWTAccessSecret       string
  JWTRefreshSecret      string
  AccessTokenExpiresIn  time.Duration
  RefreshTokenExpiresIn time.Duration
  Port                  string
}

var Env Config;

func Load() {
  godotenv.Load();
  Env = Config{
    JWTAccessSecret:       os.Getenv("JWT_ACCESS_SECRET"),
    JWTRefreshSecret:      os.Getenv("JWT_REFRESH_SECRET"),
    Port:                  os.Getenv("PORT"),
    AccessTokenExpiresIn:  DurationToMs(os.Getenv("ACCESS_TOKEN_EXPIRES_IN")),
    RefreshTokenExpiresIn: DurationToMs(os.Getenv("REFRESH_TOKEN_EXPIRES_IN")),
  };
}

func DurationToMs(duration string) time.Duration {
  re := regexp.MustCompile(`^(\d+)([smhd])$`)
  match := re.FindStringSubmatch(duration)
  
  if match == nil {
    return 7 * 24 * time.Hour // default 7 days
  }

  value, _ := strconv.Atoi(match[1])
  unit := match[2]

  switch unit {
  case "s": return time.Duration(value) * time.Second
  case "m": return time.Duration(value) * time.Minute
  case "h": return time.Duration(value) * time.Hour
  case "d": return time.Duration(value) * 24 * time.Hour
  default:  return 7 * 24 * time.Hour
  }
}

