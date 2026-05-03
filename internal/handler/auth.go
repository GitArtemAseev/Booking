package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"booking/internal/repository"
	"booking/internal/service"
)

type AuthHandler struct {
	auth *service.AuthService
	log  *logrus.Logger
}

func NewAuthHandler(auth *service.AuthService, log *logrus.Logger) *AuthHandler {
	return &AuthHandler{auth: auth, log: log}
}

// @Summary      Тестовый вход
// @Description  Возвращает токен для роли admin или user без проверки пароля
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body DummyLoginRequest true "роль"
// @Success      200 {object} object{token=string}
// @Failure      400 {object} ErrorResponse
// @Router       /dummyLogin [post]
func (h *AuthHandler) DummyLogin(c *gin.Context) {
	var req DummyLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "Неверный запрос")
		return
	}

	token, err := h.auth.DummyLogin(req.Role)
	if err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}

// @Summary      Регистрация пользователя
// @Description  Создаёт нового пользователя и возвращает его данные
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body RegisterRequest true "данные пользователя"
// @Success      201 {object} object{user=model.User}
// @Failure      400 {object} ErrorResponse
// @Failure      500 {object} ErrorResponse
// @Router       /register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "Неверный запрос")
		return
	}

	user, _, err := h.auth.Register(c.Request.Context(), req.Email, req.Password, req.Role)
	if err != nil {
		if errors.Is(err, repository.ErrEmailTaken) {
			respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "Email уже занят")
			return
		}
		h.log.WithError(err).Error("Ошибка регистрации пользователя")
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка сервера")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": user})
}

// @Summary      Логин
// @Description  Аутентификация по email и паролю, возвращает токен
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body LoginRequest true "credentials"
// @Success      200 {object} object{token=string}
// @Failure      400 {object} ErrorResponse
// @Failure      401 {object} ErrorResponse
// @Failure      500 {object} ErrorResponse
// @Router       /login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "Неверный запрос")
		return
	}

	token, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			respondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Неверный email или пароль")
			return
		}
		h.log.WithError(err).Error("Ошибка входа")
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка сервера")
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}
