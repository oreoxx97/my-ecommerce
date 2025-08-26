// internal/handler/auth_handler_test.go
package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"my-ecommerce/internal/model"
	"my-ecommerce/internal/repository"
	"my-ecommerce/internal/service"
)

func setupAuthHandler() *AuthHandler {
	repo := repository.NewAuthRepository()
	store := repository.NewInMemoryTokenStore() // ต้องมีตัวนี้ใน repository สำหรับเก็บ refresh token ชั่วคราว
	svc := service.NewAuthService(repo, store)
	return NewAuthHandler(svc)
}

func TestLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := setupAuthHandler()

	r := gin.Default()
	r.POST("/login", handler.Login)

	body := model.Credentials{
		Username: "admin",
		Password: "1234",
	}
	jsonBody, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NotEmpty(t, resp["access_token"])
	assert.NotEmpty(t, resp["refresh_token"])
}

func TestLoginInvalid(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := setupAuthHandler()

	r := gin.Default()
	r.POST("/login", handler.Login)

	body := model.Credentials{
		Username: "admin",
		Password: "wrong",
	}
	jsonBody, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := setupAuthHandler()

	r := gin.Default()
	r.Use(handler.AuthMiddleware())
	r.GET("/protected", func(c *gin.Context) {
		username := c.GetString("username")
		c.JSON(http.StatusOK, gin.H{"user": username})
	})

	// ก่อนอื่น login เพื่อเอา token
	loginBody := model.Credentials{Username: "admin", Password: "1234"}
	jsonLogin, _ := json.Marshal(loginBody)
	reqLogin, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(jsonLogin))
	reqLogin.Header.Set("Content-Type", "application/json")
	wLogin := httptest.NewRecorder()
	loginRouter := gin.Default()
	loginRouter.POST("/login", handler.Login)
	loginRouter.ServeHTTP(wLogin, reqLogin)

	var loginResp map[string]string
	json.Unmarshal(wLogin.Body.Bytes(), &loginResp)
	accessToken := loginResp["access_token"]

	// ทดสอบ middleware
	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, "admin", resp["user"])
}
