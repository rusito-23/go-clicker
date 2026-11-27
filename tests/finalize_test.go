package tests

import (
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"go-clicker/app/game"
	"net/http"
	"testing"
)

// Helpers

// Expects the game with the given id to be finished
func expectFinishGame(id int) {
	dbmock.ExpectBegin()
	dbmock.
		ExpectExec(`^UPDATE "games" SET "status" = \?, "updated_at" = \? WHERE .*\(id = \? AND status <> \?\)`).
		WithArgs(game.Finished, sqlmock.AnyArg(), id, game.Finished).
		WillReturnResult(sqlmock.NewResult(0, 1))
	dbmock.ExpectCommit()
}

// Calls the finalize endpoint for the given game
func finalize(externalID string) {
	c.Params = []gin.Param{{Key: "external_id", Value: externalID}}
	game.Finalize(c)
}

// Tests

func Test_FinalizeGame_WhenStarted(t *testing.T) {
	setUp()

	expectFindGame("EXT-ID", gameRow(1, "EXT-ID", 5, game.Started))
	expectFinishGame(1)
	expectFindGame("EXT-ID", gameRow(1, "EXT-ID", 5, game.Finished))

	finalize("EXT-ID")

	checkResponse(t, http.StatusOK)
	g := decodeGame(t)
	if g.ClickScore != 5 || g.Status != game.Finished {
		t.Errorf("unexpected game: got score %v and status %v, want 5 and finished",
			g.ClickScore, g.Status)
	}
}

func Test_FinalizeGame_WhenCreated(t *testing.T) {
	setUp()

	expectFindGame("EXT-ID", gameRow(1, "EXT-ID", 0, game.Created))
	expectFinishGame(1)
	expectFindGame("EXT-ID", gameRow(1, "EXT-ID", 0, game.Finished))

	finalize("EXT-ID")

	checkResponse(t, http.StatusOK)
	if g := decodeGame(t); g.Status != game.Finished {
		t.Errorf("unexpected status: got %v want finished", g.Status)
	}
}

func Test_FinalizeGame_Twice(t *testing.T) {
	setUp()

	// First call finishes the game
	expectFindGame("EXT-ID", gameRow(1, "EXT-ID", 5, game.Started))
	expectFinishGame(1)
	expectFindGame("EXT-ID", gameRow(1, "EXT-ID", 5, game.Finished))

	finalize("EXT-ID")

	checkResponse(t, http.StatusOK)
	first := rr.Body.String()

	// Second call finds the finished game and changes nothing:
	// no update is expected
	setUp()
	expectFindGame("EXT-ID", gameRow(1, "EXT-ID", 5, game.Finished))

	finalize("EXT-ID")

	checkResponse(t, http.StatusOK)
	if second := rr.Body.String(); second != first {
		t.Errorf("finishing twice changed the game: got %v want %v", second, first)
	}
}

func Test_FinalizeGame_WhenNotFound(t *testing.T) {
	setUp()

	dbmock.
		ExpectQuery(`^SELECT .*`).
		WithArgs("EXT-ID").
		WillReturnRows(sqlmock.NewRows(gameColumns))

	finalize("EXT-ID")

	checkResponse(t, http.StatusNotFound)
	expected := `{"message":"Game not found"}`
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), expected)
	}
}
