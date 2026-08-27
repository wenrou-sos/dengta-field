package app

import (
	"dengta-field/internal/clock"
	"dengta-field/internal/gateway"
	"dengta-field/internal/store"
	"log/slog"
)

type App struct {
	Repo    store.Repository
	Clock   clock.Clock
	Gateway gateway.Gateway
	Logger  *slog.Logger
}

func New(repo store.Repository, clk clock.Clock, deviceGateway gateway.Gateway, logger *slog.Logger) *App {
	return &App{Repo: repo, Clock: clk, Gateway: deviceGateway, Logger: logger}
}

const SystemActor = "系统"
