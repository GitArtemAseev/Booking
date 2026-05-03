// @title           Booking API
// @description     Сервис бронирования переговорок
// @host            localhost:8080
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
// @description     Формат: "Bearer <token>"
package main

import (
	"context"

	_ "booking/docs"
	"booking/internal/config"
	"booking/internal/db"
	"booking/internal/router"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func main() {
	log := logrus.New()
	log.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})

	cfg := config.Load()

	pool, err := db.NewPool(context.Background(), cfg.DSN())
	if err != nil {
		log.WithError(err).Fatal("Не удалось подключиться к базе данных")
	}
	defer pool.Close()
	log.Info("Подключение к базе данных успешно")

	if err := db.RunMigrations(context.Background(), pool); err != nil {
		log.WithError(err).Fatal("Не удалось применить миграции")
	}
	log.Info("Миграции успешно применены")

	r := gin.New()
	r.Use(gin.Recovery())
	router.Setup(r, pool, log, cfg.JWTSecret)

	log.WithField("Порт", cfg.ServerPort).Info("Сервер запущен")
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.WithError(err).Fatal("Cервер остановлен с ошибкой")
	}
}
