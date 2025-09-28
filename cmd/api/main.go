package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/gabe-dev-svc/golangpractice/ifaces"
	"github.com/gabe-dev-svc/golangpractice/internal/game"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
)

func setUpDBConnection() (*pgx.Conn, error) {
	connection, err := pgx.Connect(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, fmt.Errorf("failed to connecto to database: %w", err)
	}
	return connection, nil
}

type GamesResponse struct {
	Games []game.Game `json:"games"`
}

type handler struct {
	ctx          context.Context
	gamesService ifaces.GameService
}

func (h *handler) GetAllGames(w http.ResponseWriter, r *http.Request) {
	allGames, err := h.gamesService.GetGames(h.ctx)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte("server error"))
	}
	response, err := json.Marshal(GamesResponse{Games: allGames})
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte("server error"))
	}
	w.Write(response)
}

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	ctx := context.Background()
	logger := log.Logger.With().Caller().Logger()
	ctx = logger.WithContext(ctx)

	dbConnection, err := setUpDBConnection()
	if err != nil {
		logger.Panic().Err(err).Msg("setUpDbConnection failed")
	}

	gamesService := &game.GamesService{
		DBConn: *dbConnection,
	}

	h := handler{
		gamesService: gamesService,
	}

	r.Get("/games", h.GetAllGames)
	http.ListenAndServe(":3000", r)
}
