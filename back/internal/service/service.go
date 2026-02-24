package service

import (
	"search-job/internal/resume" // Путь к папке, где лежит твой data.go
	"search-job/pkg/postgres"

	"github.com/labstack/echo/v4"
)

const (
    InvalidParams       = "invalid params"
    InternalServerError = "internal error"
)

type Service struct {
    db     *postgres.DB
    logger echo.Logger

    itemRepo *resume.Repo 
}

func NewService(db *postgres.DB, logger echo.Logger) *Service {
    svc := &Service{
        db:     db,
        logger: logger,
    }
    svc.initRepositories(db)
    return svc
}

func (s *Service) initRepositories(db *postgres.DB) {

    s.itemRepo = resume.NewRepo(db)
}

type Response struct {
    Object       any    `json:"object,omitempty"`
    ErrorMessage string `json:"error,omitempty"`
}

func (s *Service) NewError(err string) (int, *Response) {
    return 400, &Response{ErrorMessage: err}
}