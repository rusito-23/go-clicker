package tests

import (
	"encoding/json"
	"fmt"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"go-clicker/app/game"
	"net/http"
	"testing"
	"time"
)

// Helpers

// The columns of the `games` table
var gameColumns = []string{
	"id", "created_at", "updated_at", "deleted_at", "external_id", "click_score", "status",
}

// The creation date of the test games
var testTime = time.Date(2021, 8, 8, 20, 36, 3, 0, time.UTC)

// Creates the rows for a single game
func gameRow(id int, externalID string, score int, status string) *sqlmock.Rows {
	return sqlmock.NewRows(gameColumns).
		AddRow(id, testTime, testTime, nil, externalID, score, status)
}

// Expects the game to be retrieved by its external id
func expectFindGame(externalID string, rows *sqlmock.Rows) {
	dbmock.
		ExpectQuery(`^SELECT \* FROM "games" WHERE .*"external_id" = \?`).
		WithArgs(externalID).
		WillReturnRows(rows)
}

// Expects a click on the game with the given id
func expectClickGame(id int, rowsAffected int64) {
	dbmock.ExpectBegin()
	dbmock.
		ExpectExec(`^UPDATE "games" SET "click_score" = click_score \+ 1, "status" = \?, "updated_at" = \? WHERE .*\(id = \? AND status <> \?\)`).
		WithArgs(game.Started, sqlmock.AnyArg(), id, game.Finished).
		WillReturnResult(sqlmock.NewResult(0, rowsAffected))
	dbmock.ExpectCommit()
}

// Decodes the `game` of the response
func decodeGame(t *testing.T) game.Response {
	var body struct {
		Game game.Response `json:"game"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("could not decode the response %q: %v", rr.Body.String(), err)
	}
	return body.Game
}

// Checks the status code and the expectations
func checkResponse(t *testing.T, expectedStatus int) {
	if err := dbmock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
	if status := rr.Code; status != expectedStatus {
		t.Errorf("handler returned wrong status code: got %v want %v (body %v)",
			status, expectedStatus, rr.Body.String())
	}
}

// Calls the click endpoint for the given game
func click(externalID string) {
	c.Params = []gin.Param{{Key: "external_id", Value: externalID}}
	game.Click(c)
}

// Tests

func Test_ClickGame_WhenCreated(t *testing.T) {
	setUp()

	expectFindGame("EXT-ID", gameRow(1, "EXT-ID", 0, game.Created))
	expectClickGame(1, 1)
	expectFindGame("EXT-ID", gameRow(1, "EXT-ID", 1, game.Started))

	click("EXT-ID")

	checkResponse(t, http.StatusOK)
	g := decodeGame(t)
	if g.ClickScore != 1 || g.Status != game.Started {
		t.Errorf("unexpected game: got score %v and status %v, want 1 and started",
			g.ClickScore, g.Status)
	}
}

func Test_ClickGame_WhenStarted(t *testing.T) {
	setUp()

	expectFindGame("EXT-ID", gameRow(1, "EXT-ID", 5, game.Started))
	expectClickGame(1, 1)
	expectFindGame("EXT-ID", gameRow(1, "EXT-ID", 6, game.Started))

	click("EXT-ID")

	checkResponse(t, http.StatusOK)
	g := decodeGame(t)
	if g.ClickScore != 6 || g.Status != game.Started {
		t.Errorf("unexpected game: got score %v and status %v, want 6 and started",
			g.ClickScore, g.Status)
	}
}

func Test_ClickGame_WhenFinished(t *testing.T) {
	setUp()

	// No update is expected
	expectFindGame("EXT-ID", gameRow(1, "EXT-ID", 5, game.Finished))

	click("EXT-ID")

	checkResponse(t, http.StatusPreconditionFailed)
	expected := `{"message":"Invalid game state"}`
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), expected)
	}
}

func Test_ClickGame_WhenFinishedMeanwhile(t *testing.T) {
	setUp()

	// The update finds no unfinished game
	expectFindGame("EXT-ID", gameRow(1, "EXT-ID", 5, game.Started))
	expectClickGame(1, 0)

	click("EXT-ID")

	checkResponse(t, http.StatusPreconditionFailed)
	expected := `{"message":"Invalid game state"}`
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), expected)
	}
}

func Test_ClickGame_WhenNotFound(t *testing.T) {
	setUp()

	dbmock.
		ExpectQuery(`^SELECT .*`).
		WithArgs("EXT-ID").
		WillReturnError(fmt.Errorf("Unit Test Select error"))

	click("EXT-ID")

	checkResponse(t, http.StatusNotFound)
	expected := `{"message":"Game not found"}`
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), expected)
	}
}
