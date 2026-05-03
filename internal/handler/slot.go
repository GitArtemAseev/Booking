package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"booking/internal/service"
)

type SlotHandler struct {
	slots *service.SlotService
	log   *logrus.Logger
}

func NewSlotHandler(slots *service.SlotService, log *logrus.Logger) *SlotHandler {
	return &SlotHandler{slots: slots, log: log}
}

// @Summary      Свободные слоты переговорки
// @Description  Возвращает доступные для бронирования 30-минутные слоты на дату
// @Tags         slots
// @Produce      json
// @Security     BearerAuth
// @Param        roomId path  string true  "ID переговорки"
// @Param        date   query string true  "дата в формате YYYY-MM-DD" example:"2026-04-07"
// @Success      200 {object} object{slots=[]model.Slot}
// @Failure      400 {object} ErrorResponse
// @Failure      404 {object} ErrorResponse
// @Failure      500 {object} ErrorResponse
// @Router       /rooms/{roomId}/slots/list [get]
func (h *SlotHandler) List(c *gin.Context) {
	roomID, err := uuid.Parse(c.Param("roomId"))
	if err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "Неверный формат roomId")
		return
	}

	dateStr := c.Query("date")
	if dateStr == "" {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "Параметр date обязателен")
		return
	}
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "Неверный формат date, ожидается YYYY-MM-DD")
		return
	}

	slots, err := h.slots.ListAvailable(c.Request.Context(), roomID, date)
	if err != nil {
		if err == service.ErrNotFound {
			respondError(c, http.StatusNotFound, "ROOM_NOT_FOUND", "Переговорка не найдена")
			return
		}
		h.log.WithError(err).Error("Ошибка получения слотов")
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка сервера")
		return
	}
	c.JSON(http.StatusOK, gin.H{"slots": slots})
}
