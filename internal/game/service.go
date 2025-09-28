package game

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
)

type GamesService struct {
	DBConn pgx.Conn
}

func (g *GamesService) GetGames(ctx context.Context) ([]Game, error) {
	logger := log.Ctx(ctx)
	response := []Game{}
	tx, err := g.DBConn.Begin(ctx)
	if err != nil {
		logger.Error().Err(err).Msg("failed to begin database transaction")
		return response, fmt.Errorf("db connection failed: %w", err)
	}
	rows, err := tx.Query(ctx, "SELECT * FROM Games")
	if err != nil {
		logger.Error().Err(err).Msg("failed to execute select")
		return response, fmt.Errorf("query failed: %w", err)
	}
	games, err := pgx.CollectRows(rows, pgx.RowTo[Game])
	if err != nil {
		return response, fmt.Errorf("failed to marshal data: %w", err)
	}
	return games, nil
}
