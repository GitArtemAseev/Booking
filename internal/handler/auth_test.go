package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"booking/internal/model"
	"booking/internal/repository"
	"booking/internal/service"
)

func init() {
	gin.SetMode(gin.TestMode)
}

type mockRepo struct {
	user *model.User
	err  error
}

func (m *mockRepo) Create(_ context.Context, _, _, _ string) (*model.User, error) {
	return m.user, m.err
}

func (m *mockRepo) GetUserByEmail(_ context.Context, _ string) (*model.User, error) {
	return m.user, m.err
}

func setupRouter(repo service.UserRepo) *gin.Engine {
	svc := service.NewAuthService(repo, "secret_key")
	h := NewAuthHandler(svc, logrus.New())

	r := gin.New()
	r.POST("/dummyLogin", h.DummyLogin)
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)
	return r
}

func post(r *gin.Engine, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestDummyLogin_ReturnsToken(t *testing.T) {
	w := post(setupRouter(&mockRepo{}), "/dummyLogin", `{"role":"admin"}`)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.NotEmpty(t, resp["token"])
}

func TestDummyLogin_InvalidRole(t *testing.T) {
	w := post(setupRouter(&mockRepo{}), "/dummyLogin", `{"role":"invalid"}`)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDummyLogin_MissingBody(t *testing.T) {
	w := post(setupRouter(&mockRepo{}), "/dummyLogin", `{}`)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRegister_Success(t *testing.T) {
	id := uuid.New()
	repo := &mockRepo{user: &model.User{ID: id, Email: "u@test.com", Role: "user"}}

	w := post(setupRouter(repo), "/register", `{"email":"u@test.com","password":"12345678","role":"user"}`)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestRegister_EmailTaken(t *testing.T) {
	repo := &mockRepo{err: repository.ErrEmailTaken}

	w := post(setupRouter(repo), "/register", `{"email":"taken@test.com","password":"12345678","role":"user"}`)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRegister_InvalidEmail(t *testing.T) {
	w := post(setupRouter(&mockRepo{}), "/register", `{"email":"not_email","password":"12345678","role":"user"}`)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestLogin_Success(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("12345678"), bcrypt.MinCost)
	hashStr := string(hash)
	repo := &mockRepo{user: &model.User{ID: uuid.New(), Role: "user", PasswordHash: &hashStr}}

	w := post(setupRouter(repo), "/login", `{"email":"u@test.com","password":"12345678"}`)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.NotEmpty(t, resp["token"])
}

func TestLogin_WrongPassword(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct"), bcrypt.MinCost)
	hashStr := string(hash)
	repo := &mockRepo{user: &model.User{ID: uuid.New(), PasswordHash: &hashStr}}

	w := post(setupRouter(repo), "/login", `{"email":"u@test.com","password":"wrong"}`)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
