package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"booking/internal/handler"
	"booking/internal/middleware"
	"booking/internal/repository"
	"booking/internal/service"
)

func Setup(r *gin.Engine, db *pgxpool.Pool, log *logrus.Logger, jwtSecret string) {
	r.GET("/_info", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	userRepo := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(userRepo, jwtSecret)
	authHandler := handler.NewAuthHandler(authSvc, log)
	r.POST("/dummyLogin", authHandler.DummyLogin)
	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)

	auth := middleware.Auth(jwtSecret)
	admin := middleware.RequireRole("admin")
	user := middleware.RequireRole("user")

	roomRepo := repository.NewRoomRepository(db)
	roomSvc := service.NewRoomService(roomRepo)
	roomHandler := handler.NewRoomHandler(roomSvc, log)
	r.GET("/rooms/list", auth, roomHandler.List)
	r.POST("/rooms/create", auth, admin, roomHandler.Create)

	scheduleRepo := repository.NewScheduleRepository(db)
	scheduleSvc := service.NewScheduleService(scheduleRepo, roomRepo)
	scheduleHandler := handler.NewScheduleHandler(scheduleSvc, log)
	r.POST("/rooms/:roomId/schedule/create", auth, admin, scheduleHandler.Create)

	slotRepo := repository.NewSlotRepository(db)
	slotSvc := service.NewSlotService(slotRepo, scheduleRepo, roomRepo)
	slotHandler := handler.NewSlotHandler(slotSvc, log)
	r.GET("/rooms/:roomId/slots/list", auth, slotHandler.List)

	bookingRepo := repository.NewBookingRepository(db)
	bookingSvc := service.NewBookingService(bookingRepo, slotRepo)
	bookingHandler := handler.NewBookingHandler(bookingSvc, log)
	r.POST("/bookings/create", auth, user, bookingHandler.Create)
	r.POST("/bookings/:bookingId/cancel", auth, user, bookingHandler.Cancel)
	r.GET("/bookings/list", auth, admin, bookingHandler.ListAll)
	r.GET("/bookings/my", auth, user, bookingHandler.ListMy)
}
