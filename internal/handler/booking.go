package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"booking/internal/middleware"
	"booking/internal/repository"
	"booking/internal/service"
)

type BookingHandler struct {
	bookings *service.BookingService
	log      *logrus.Logger
}

func NewBookingHandler(bookings *service.BookingService, log *logrus.Logger) *BookingHandler {
	return &BookingHandler{bookings: bookings, log: log}
}

// @Summary      Забронировать слот
// @Description  Только для user. Один слот - одна активная бронь
// @Tags         bookings
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body CreateBookingRequest true "ID слота"
// @Success      201 {object} object{booking=model.Booking}
// @Failure      400 {object} ErrorResponse
// @Failure      404 {object} ErrorResponse
// @Failure      409 {object} ErrorResponse
// @Failure      500 {object} ErrorResponse
// @Router       /bookings/create [post]
func (h *BookingHandler) Create(c *gin.Context) {
	var req CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "Неверный запрос")
		return
	}

	userID, _ := uuid.Parse(c.GetString(middleware.CtxUserID))

	booking, err := h.bookings.Create(c.Request.Context(), req.SlotID, userID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			respondError(c, http.StatusNotFound, "SLOT_NOT_FOUND", "Слот не найден")
		case errors.Is(err, service.ErrSlotInPast):
			respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "Нельзя забронировать прошедший слот")
		case errors.Is(err, repository.ErrSlotAlreadyBooked):
			respondError(c, http.StatusConflict, "SLOT_ALREADY_BOOKED", "Слот уже занят")
		default:
			h.log.WithError(err).Error("Ошибка создания брони")
			respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка сервера")
		}
		return
	}
	c.JSON(http.StatusCreated, gin.H{"booking": booking})
}

// @Summary      Отменить бронирование
// @Description  Только для user. Можно отменить только свою бронь
// @Tags         bookings
// @Produce      json
// @Security     BearerAuth
// @Param        bookingId path string true "ID бронирования"
// @Success      200 {object} object{booking=model.Booking}
// @Failure      400 {object} ErrorResponse
// @Failure      403 {object} ErrorResponse
// @Failure      404 {object} ErrorResponse
// @Failure      500 {object} ErrorResponse
// @Router       /bookings/{bookingId}/cancel [post]
func (h *BookingHandler) Cancel(c *gin.Context) {
	bookingID, err := uuid.Parse(c.Param("bookingId"))
	if err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST", "Неверный формат bookingId")
		return
	}

	userID, _ := uuid.Parse(c.GetString(middleware.CtxUserID))

	booking, err := h.bookings.Cancel(c.Request.Context(), bookingID, userID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			respondError(c, http.StatusNotFound, "BOOKING_NOT_FOUND", "Бронь не найдена")
		case errors.Is(err, service.ErrForbidden):
			respondError(c, http.StatusForbidden, "FORBIDDEN", "Нельзя отменить чужую бронь")
		default:
			h.log.WithError(err).Error("Ошибка отмены брони")
			respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка сервера")
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"booking": booking})
}

// @Summary      Все бронирования
// @Description  Только для admin. Поддерживает пагинацию
// @Tags         bookings
// @Produce      json
// @Security     BearerAuth
// @Param        page     query int false "номер страницы (по умолчанию 1)"
// @Param        pageSize query int false "размер страницы (по умолчанию 20, макс 100)"
// @Success      200 {object} object{bookings=[]model.Booking,pagination=object{page=int,pageSize=int,total=int}}
// @Failure      403 {object} ErrorResponse
// @Failure      500 {object} ErrorResponse
// @Router       /bookings/list [get]
func (h *BookingHandler) ListAll(c *gin.Context) {
	page, pageSize := pagination(c)

	bookings, total, err := h.bookings.ListAll(c.Request.Context(), page, pageSize)
	if err != nil {
		h.log.WithError(err).Error("Ошибка получения списка броней")
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка сервера")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"bookings": bookings,
		"pagination": gin.H{
			"page":     page,
			"pageSize": pageSize,
			"total":    total,
		},
	})
}

// @Summary      Мои бронирования
// @Description  Бронирования текущего пользователя (только будущие слоты)
// @Tags         bookings
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} object{bookings=[]model.Booking}
// @Failure      500 {object} ErrorResponse
// @Router       /bookings/my [get]
func (h *BookingHandler) ListMy(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString(middleware.CtxUserID))

	bookings, err := h.bookings.ListMy(c.Request.Context(), userID)
	if err != nil {
		h.log.WithError(err).Error("Ошибка получения броней пользователя")
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка сервера")
		return
	}
	c.JSON(http.StatusOK, gin.H{"bookings": bookings})
}

func pagination(c *gin.Context) (page, pageSize int) {
	page = 1
	pageSize = 20
	if v, err := strconv.Atoi(c.Query("page")); err == nil && v >= 1 {
		page = v
	}
	if v, err := strconv.Atoi(c.Query("pageSize")); err == nil && v >= 1 {
		if v > 100 {
			v = 100
		}
		pageSize = v
	}
	return
}
