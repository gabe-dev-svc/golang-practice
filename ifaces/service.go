package ifaces

import (
	"context"

	"github.com/gabe-dev-svc/golangpractice/internal/game"
)

type GameService interface {
	GetGames(context.Context) ([]game.Game, error)
}
