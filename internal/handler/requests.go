package handler

import "github.com/google/uuid"

type DummyLoginRequest struct {
	Role string `json:"role" binding:"required" enums:"admin,user" example:"user"`
}

type RegisterRequest struct {
	Email    string `json:"email"    binding:"required,email"                               example:"example@example.com"`
	Password string `json:"password" binding:"required"                                     example:"12345678"`
	Role     string `json:"role"     binding:"required,oneof=admin user" enums:"admin,user" example:"admin"`
}

type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email" example:"example@example.com"`
	Password string `json:"password" binding:"required"       example:"12345678"`
}

type CreateRoomRequest struct {
	Name        string  `json:"name"        binding:"required" example:"Малая"`
	Description *string `json:"description"                    example:"Небольшая переговорка"`
	Capacity    *int    `json:"capacity"                       example:"4"`
}

type CreateScheduleRequest struct {
	DaysOfWeek []int  `json:"daysOfWeek" binding:"required" example:"1,2,3,4,5"`
	StartTime  string `json:"startTime"  binding:"required" example:"09:00"`
	EndTime    string `json:"endTime"    binding:"required" example:"18:00"`
}

type CreateBookingRequest struct {
	SlotID uuid.UUID `json:"slotId" binding:"required" example:"11111111-1111-1111-1111-111111111111"`
}

type ErrorResponse struct {
	Code    string `json:"code"    example:"INVALID_REQUEST"`
	Message string `json:"message" example:"неверный запрос"`
}
