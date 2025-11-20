package model

import (
    "github.com/golang-jwt/jwt/v5"
)

// Struct User sesuai data user
type User struct {
    ID       int    `json:"id"`
    Username string `json:"username"`
    Password string `json:"password"`
    Role     string `json:"role"`
    AlumniID  *int    `json:"alumni_id"`
}

// Struct JWTClaims untuk JWT token
type JWTClaims struct {
    UserID   int    `json:"user_id"`
    Username string `json:"username"`
    Role     string `json:"role"`
   AlumniID  *int    `json:"alumni_id"`
    jwt.RegisteredClaims
}
