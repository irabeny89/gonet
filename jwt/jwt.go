package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWTRegisteredClaimsOptions is a struct that holds the options for creating JWT registered claims.
//
// Fields:
//
//	Aud: An array of strings representing the audience for the token.
//	ExpiresAt: A time.Duration representing the expiration time of the token.
//	IssuedAt: A time.Time representing the time the token was issued.
//	Issuer: A string representing the issuer of the token.
//	JTI: A string representing the unique identifier for the token.
//	NotBefore: A time.Time representing the time the token can be used.
//	Subject: A string representing the subject of the token.
//
// Methods:
//
//	NewJWTRegisteredClaims: Creates a new JWTRegisteredClaims instance with the provided options.
//
// Example usage:
// 
//	 options := JWTRegisteredClaimsOptions{
//			Issuer: "my-app",
//			Subject: "user-id",
//			Audience: []string{"my-app"},
//			ExpiresAt: 24 * time.Hour,
//			IssuedAt: time.Now(),
//			NotBefore: time.Now(),
//			JTI: "1234567890",
//		}
type JWTRegisteredClaimsOptions struct {
	Aud       []string
	ExpiresAt time.Duration
	IssuedAt  time.Time
	Issuer    string
	JTI       string
	NotBefore time.Time
	Subject   string
}
type AuthPayload struct {
	UserID string   `json:"user_id"`
	Email  string   `json:"email"`
	Roles  []string `json:"roles"`
}

// NewJWTRegisteredClaims creates a new JWTRegisteredClaims instance with the provided options.
//
// Default values:
//
//	IssuedAt: time.Now()
//	NotBefore: time.Now()
//	ExpiresAt: 24 * time.Hour
func NewJWTRegisteredClaims(opt *JWTRegisteredClaimsOptions) *jwt.RegisteredClaims {
	now := time.Now()
	if opt.IssuedAt.IsZero() {
		opt.IssuedAt = now
	}
	if opt.NotBefore.IsZero() {
		opt.NotBefore = now
	}
	if opt.ExpiresAt == 0 {
		opt.ExpiresAt = 24 * time.Hour
	}
	return &jwt.RegisteredClaims{
		Audience:  opt.Aud,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(opt.ExpiresAt)),
		IssuedAt:  jwt.NewNumericDate(opt.IssuedAt),
		NotBefore: jwt.NewNumericDate(opt.NotBefore),
		Issuer:    opt.Issuer,
		ID:        opt.JTI,
		Subject:   opt.Subject,
	}
}

// JWTClaims is a custom claims type that embeds AuthPayload and jwt.RegisteredClaims.
//
// Use NewJWTRegisteredClaims() to create registered claims.
type JWTClaims struct {
	*AuthPayload
	jwt.RegisteredClaims
}

// GenerateJWT creates a new JWT token using the provided claims.
//
// Example:
//
//	claims := JWTClaims{
//		AuthPayload: AuthPayload{
//			UserID: 1,
//			Email:  "test@example.com",
//		},
//		RegisteredClaims: NewJWTRegisteredClaims(JWTRegisteredClaimsOptions{
//			Issuer:    "example.com",
//			Subject:   "user",
//			Aud:       "example.com",
//			NotBefore: time.Now(),
//			ExpiresAt: time.Now().Add(time.Hour),
//			JTI:       "123456789",
//		}),
//	}
//	token, err := claims.GenerateToken(os.Getenv("JWT_SECRET"))
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println(token)
func (claims JWTClaims) GenerateToken(secret string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseJWT parses a JWT token using the provided secret.
//
// Example:
//
//	claims, err := ParseJWT(os.Getenv("JWT_SECRET"), token)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println(claims.AuthPayload)
func ParseToken(secret string, tokenStr string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &JWTClaims{}, func(token *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.ErrSignatureInvalid
}
