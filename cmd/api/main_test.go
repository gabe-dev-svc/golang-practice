package main

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gabe-dev-svc/golangpractice/ifaces"
	"github.com/gabe-dev-svc/golangpractice/internal/game"
	"github.com/gabe-dev-svc/golangpractice/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type TestSuite struct {
	suite.Suite

	mockGamesService *mocks.MockGameService
	handler          *handler
}

func (s *TestSuite) SetupTest() {
	mockGamesService := mocks.NewMockGameService(s.T())
	ctx := context.Background()
	mockHandler := &handler{
		gamesService: ifaces.GameService(mockGamesService),
		ctx:          ctx,
	}
	s.handler = mockHandler
	s.mockGamesService = mockGamesService
}

func TestAll(t *testing.T) {
	suite.Run(t, new(TestSuite))
}

func (s *TestSuite) Test_GetGamesHappyPath() {
	s.mockGamesService.On("GetGames", mock.Anything).Return([]game.Game{
		game.Game{
			StartTime: time.Now().UTC().Add(-5 * time.Minute),
			EndTime:   time.Now().UTC().Add(85 * time.Minute),
			Sport:     game.SportSoccer,
		},
	}, nil)
	req := httptest.NewRequest("GET", "/games", nil)
	rr := httptest.NewRecorder()
	s.handler.GetAllGames(rr, req)
	s.Equal(200, rr.Code)
}
