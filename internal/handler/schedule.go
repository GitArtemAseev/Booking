package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"booking/internal/repository"
	"booking/internal/service"
)

type ScheduleHandler struct {
	schedules *service.ScheduleService
	log       *logrus.Logger
}

func NewScheduleHandler(schedules *service.ScheduleService, log *logrus.Logger) *ScheduleHandler {
	return &ScheduleHandler{schedules: schedules, log: log}
}

// @Summary      Создать расписание переговорки
// @Description  Только для admin. Определяет рабочие дни (ISO: 1=пн..7=вс) и часы
// @Tags         schedules
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        roomId path  string                true "ID переговорки"
// @Param        body   body  CreateScheduleRequest true "расписание"
// @Success      201 {object} object{schedule=model.Schedule}
// @Failure      400 {object} ErrorResponse
// @Failure      403 {object} ErrorResponse
// @Failure      404 {object} ErrorResponse
// @Failure      409 {object} ErrorResponse
// @Failure      500 {object} ErrorResponse
// @Router       /rooms/{roomId}/schedule/create [post]
func (h *ScheduleHandler) Create(c *gin.Context) {
	roomID, err := uuid.Parse(c.Param("roomId"))
	if err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "Неверный формат roomId")
		return
	}

	var req CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "Неверный запрос")
		return
	}

	schedule, err := h.schedules.Create(c.Request.Context(), roomID, req.DaysOfWeek, req.StartTime, req.EndTime)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			respondError(c, http.StatusNotFound, "ROOM_NOT_FOUND", "Переговорка не найдена")
		case errors.Is(err, repository.ErrScheduleExists):
			respondError(c, http.StatusConflict, "SCHEDULE_EXISTS", "Расписание для переговорки уже существует")
		default:
			h.log.WithError(err).Error("Ошибка создания расписания")
			respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка сервера")
		}
		return
	}
	c.JSON(http.StatusCreated, gin.H{"schedule": schedule})
}
