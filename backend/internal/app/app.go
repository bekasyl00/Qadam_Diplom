package app

import (
	"database/sql"
	"log/slog"
	"net/http"
	"vibe-moggers/backend/internal/access"
	"vibe-moggers/backend/internal/ai"
	"vibe-moggers/backend/internal/config"
	"vibe-moggers/backend/internal/offers"
	"vibe-moggers/backend/internal/portfolio"
	"vibe-moggers/backend/internal/server"
	"vibe-moggers/backend/internal/tasks"
	"vibe-moggers/backend/internal/teams"
)

func New(db *sql.DB, cfg config.Config, logger *slog.Logger) http.Handler {
	handler := server.NewConfigured(db, logger, cfg.AIMode, cfg.DemoMode || access.Enabled(),
		ai.RegisterCards(db, logger),
		teams.NewHandler(db, logger).Register,
		tasks.NewHandler(tasks.NewStore(db), logger).Register,
		portfolio.Register(db, logger, nil),
		offers.NewHandler(offers.NewStore(db, tasks.SQLAccess{}), logger).Register,
		ai.NewWithBase(cfg.AIMode, cfg.OpenAIKey, cfg.OpenAIModel, cfg.AIBaseURL).Register(logger),
		ai.NewAssistantWithBase(cfg.AIMode, cfg.OpenAIKey, cfg.OpenAIModel, cfg.TranscribeModel, cfg.AIBaseURL, tasks.NewStore(db)).Register(logger))
	if !cfg.DemoMode && access.Enabled() {
		return access.Protect(db, logger, handler)
	}
	return handler
}
