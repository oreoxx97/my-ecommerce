package errors

import "errors"

var (
	ErrInvalidCredential      = errors.New("invalid credential")
	ErrInvalidToken           = errors.New("invalid token")
	ErrRefreshTokenExpired    = errors.New("refresh token expired")
	ErrRefreshTokenRevoked    = errors.New("refresh token revoked")
	ErrMalformedAuthorization = errors.New("malformed authorization header")
)
