package util

import (
  "github.com/golang-jwt/jwt/v5"
  "backend/config"
)

type JWTType int

const (
  AccessToken JWTType = iota
  RefreshToken
)

func GenerateJWT(userId string, email string, ttype JWTType) (string, error) {
  if ttype == AccessToken {
    token_secret := config.env.JWTAccessSecret;
    token_expires := config.env.AccessTokenExpiresIn;
  } else {
    token_secret := config.env.JWTRefreshSecret;
    token_expires := config.env.RefreshTokenExpiresIn;
  }

  token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
    "userId": userId,
    "email":  email,
    "exp":    time.Now().Add(token_expires).Unix(),
  })
  return token.SignedString(token_secret)
}

func ParseJWT(tokenStr string, type JWTType) (jwt.MapClaims, error) {
  if ttype == AccessToken {
    token_secret := config.env.JWTAccessSecret;
  } else {
    token_secret := config.env.JWTRefreshSecret;
  }

  token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
    if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
      return nil, fmt.Errorf("Unexpected signing method");
    }
    return token_secret, nil;
  })
  if err != nil || !token.Valid {
    return nil, fmt.Errorf("Invalid token");
  }
  return token.Claims.(jwt.MapClaims), nil;
}
