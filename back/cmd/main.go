package main

import (
	"context"
	"search-job/internal/config"
	"search-job/internal/service"
	"search-job/pkg/logs"
	"search-job/pkg/postgres"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

func main() {
    ctx := context.Background()
    defer ctx.Done()

    logger := logs.NewLogger(false)

    cfg, err := config.NewConfig()
    if err != nil {
        logger.Fatal(err)
    }

    db, err := postgres.Connect(ctx, cfg.Postgres)
    if err != nil {
        logger.Fatal(err)
    }
    log.Info("Postgres successfully connected")

    svc := service.NewService(db, logger)

    router := echo.New()

    // Делаем группу по ТЗ: /api/v1
    v1 := router.Group("/api/v1")

    // Настраиваем пути для товаров
    v1.GET("/items/:id", svc.GetItem)   // Получить один товар по ID
    v1.POST("/items", svc.CreateItem)   // Создать товар

    router.Logger.Fatal(router.Start(":" + cfg.GetWebPort()))
}