package http

import (
	"log/slog"

	"maiscont/internal/config"
	"maiscont/internal/conversion"
	"maiscont/internal/repository"
	"maiscont/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Dependencies struct {
	Config    config.Config
	Logger    *slog.Logger
	DB        *pgxpool.Pool
	Storage   *service.LocalStorage
	Processor *service.Processor
	Converter *conversion.Manager
	Files     *repository.FileRepository
}

type Handler struct {
	cfg       config.Config
	logger    *slog.Logger
	db        *pgxpool.Pool
	storage   *service.LocalStorage
	processor *service.Processor
	converter *conversion.Manager
	files     *repository.FileRepository
}

func NewHandler(deps Dependencies) *Handler {
	return &Handler{
		cfg:       deps.Config,
		logger:    deps.Logger,
		db:        deps.DB,
		storage:   deps.Storage,
		processor: deps.Processor,
		converter: deps.Converter,
		files:     deps.Files,
	}
}
