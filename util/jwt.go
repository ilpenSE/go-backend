package util

import (
  "github.com/golang-jwt/jwt/v5"
  "backend/config"
  "fmt"
  "time"
)

type JWTType int

const (
  JWTAccessToken JWTType = iota
  JWTRefreshToken
)

func GenerateJWT(userId string, email string, ttype JWTType) (string, error) {
  var tokenSecret []byte
  var tokenExpires time.Duration
  if ttype == JWTAccessToken {
    tokenSecret = []byte(config.Env.JWTAccessSecret)
    tokenExpires = config.Env.AccessTokenExpiresIn
  } else {
    tokenSecret = []byte(config.Env.JWTRefreshSecret)
    tokenExpires = config.Env.RefreshTokenExpiresIn
  }

  token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
    "userId": userId,
    "email":  email,
    "exp":    time.Now().Add(tokenExpires).Unix(),
  })
  return token.SignedString(tokenSecret)
}

func ParseJWT(tokenStr string, ttype JWTType) (jwt.MapClaims, error) {
  var tokenSecret []byte;
  if ttype == JWTAccessToken {
    tokenSecret = []byte(config.Env.JWTAccessSecret)
  } else {
    tokenSecret = []byte(config.Env.JWTRefreshSecret)
  }

  token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
    if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
      return nil, fmt.Errorf("Unexpected signing method");
    }
    return tokenSecret, nil;
  })
  if err != nil || !token.Valid {
    return nil, fmt.Errorf("Invalid token");
  }
  return token.Claims.(jwt.MapClaims), nil;
}
