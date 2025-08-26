package handler

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    myerr "my-ecommerce/internal/errors"
    "my-ecommerce/internal/model"
    "my-ecommerce/internal/service"
)

type AuthHandler struct {
    service service.AuthService
}

func NewAuthHandler(s service.AuthService) *AuthHandler {
    return &AuthHandler{s}
}

func (h *AuthHandler) Login(c *gin.Context) {
    var creds model.Credentials
    if err := c.ShouldBindJSON(&creds); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
        return
    }
    access, refresh, err := h.service.Login(creds.Username, creds.Password)
    if err != nil {
        switch err {
        case myerr.ErrInvalidCredential:
            c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        default:
            c.JSON(http.StatusInternalServerError, gin.H{"error": "login failed"})
        }
        return
    }
    c.JSON(http.StatusOK, gin.H{"access_token": access, "refresh_token": refresh})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
    var req model.RefreshRequest
    if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.RefreshToken) == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
        return
    }
    newAccess, newRefresh, err := h.service.Refresh(req.RefreshToken)
    if err != nil {
        switch err {
        case myerr.ErrInvalidToken, myerr.ErrRefreshTokenExpired, myerr.ErrRefreshTokenRevoked:
            c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        default:
            c.JSON(http.StatusInternalServerError, gin.H{"error": "refresh failed"})
        }
        return
    }
    c.JSON(http.StatusOK, gin.H{"access_token": newAccess, "refresh_token": newRefresh})
}

func (h *AuthHandler) Logout(c *gin.Context) {
    var req model.RefreshRequest
    if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.RefreshToken) == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
        return
    }
    if err := h.service.Revoke(req.RefreshToken); err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}

func (h *AuthHandler) AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if !strings.HasPrefix(authHeader, "Bearer ") {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": myerr.ErrMalformedAuthorization.Error()})
            return
        }
        tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
        claims, err := h.service.ValidateAccess(tokenStr)
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
            return
        }
        c.Set("username", claims.Username)
        c.Next()
    }
}


func (h *AuthHandler) Service() service.AuthService {
    return h.service
}