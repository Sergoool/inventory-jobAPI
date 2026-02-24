package service

import (
	"net/http"
	"search-job/internal/models"
	"strconv"

	"github.com/labstack/echo/v4"
)

// Переименовали в CreateItem
func (s *Service) CreateItem(c echo.Context) error {
    var item models.Item // Используем модель товара
    err := c.Bind(&item)
    if err != nil {
        s.logger.Error(err)
        return c.JSON(s.NewError(InvalidParams))
    }

    // Вызываем метод создания из репозитория
    err = s.itemRepo.RCreateItem(c.Request().Context(), &item)
    if err != nil {
        s.logger.Error(err)
        return c.JSON(s.NewError(InternalServerError))
    }

    // Возвращаем созданный объект, чтобы увидеть ID и дату
    return c.JSON(http.StatusOK, Response{Object: item})
}

// Переименовали в GetItem
func (s *Service) GetItem(c echo.Context) error {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        s.logger.Error(err)
        return c.JSON(s.NewError(InvalidParams))
    }

    // Получаем товар из базы по ID
    item, err := s.itemRepo.RGetItemById(c.Request().Context(), id)
    if err != nil {
        s.logger.Error(err)
        return c.JSON(s.NewError(InternalServerError))
    }

    return c.JSON(http.StatusOK, Response{Object: item})
}