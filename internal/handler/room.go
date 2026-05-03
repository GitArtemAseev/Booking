package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"booking/internal/service"
)

type RoomHandler struct {
	rooms *service.RoomService
	log   *logrus.Logger
}

func NewRoomHandler(rooms *service.RoomService, log *logrus.Logger) *RoomHandler {
	return &RoomHandler{rooms: rooms, log: log}
}

// @Summary      Создать переговорку
// @Description  Только для admin
// @Tags         rooms
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body CreateRoomRequest true "данные переговорки"
// @Success      201 {object} object{room=model.Room}
// @Failure      400 {object} ErrorResponse
// @Failure      403 {object} ErrorResponse
// @Failure      500 {object} ErrorResponse
// @Router       /rooms/create [post]
func (h *RoomHandler) Create(c *gin.Context) {
	var req CreateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "неверный запрос")
		return
	}

	room, err := h.rooms.Create(c.Request.Context(), req.Name, req.Description, req.Capacity)
	if err != nil {
		h.log.WithError(err).Error("ошибка создания переговорки")
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "внутренняя ошибка сервера")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"room": room})
}

// @Summary      Список переговорок
// @Tags         rooms
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} object{rooms=[]model.Room}
// @Failure      500 {object} ErrorResponse
// @Router       /rooms/list [get]
func (h *RoomHandler) List(c *gin.Context) {
	rooms, err := h.rooms.List(c.Request.Context())
	if err != nil {
		h.log.WithError(err).Error("ошибка получения списка переговорок")
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "внутренняя ошибка сервера")
		return
	}
	c.JSON(http.StatusOK, gin.H{"rooms": rooms})
}
