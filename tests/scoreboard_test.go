package tests

import (
	"encoding/json"
	"fmt"
	"github.com/DATA-DOG/go-sqlmock"
	"go-clicker/app/game"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Helpers

// Expects the finished games to be listed, sorted, with the given limit
func expectListGames(limit int, rows *sqlmock.Rows) {
	dbmock.
		ExpectQuery(fmt.Sprintf(
			`^SELECT \* FROM "games" WHERE .*\(\(status = \?\)\) ORDER BY click_score DESC,updated_at ASC,id ASC LIMIT %d$`,
			limit,
		)).
		WithArgs(game.Finished).
		WillReturnRows(rows)
}

// Calls the scoreboard endpoint with the given query
func scoreboard(query string) {
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/game/scoreboard"+query, nil)
	game.Scoreboard(c)
}

// Decodes the `games` of the response
func decodeGames(t *testing.T) []game.ScoreGameResponse {
	var body struct {
		Games []game.ScoreGameResponse `json:"games"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("could not decode the response %q: %v", rr.Body.String(), err)
	}
	return body.Games
}

// Tests

func Test_Scoreboard_ListsFinishedGamesInOrder(t *testing.T) {
	setUp()

	// The database returns the games in the requested order
	first := testTime
	later := testTime.Add(time.Hour)
	expectListGames(10, sqlmock.NewRows(gameColumns).
		AddRow(3, testTime, first, nil, "EXT-3", 20, game.Finished).
		AddRow(1, testTime, first, nil, "EXT-1", 7, game.Finished).
		AddRow(2, testTime, later, nil, "EXT-2", 7, game.Finished))

	scoreboard("")

	checkResponse(t, http.StatusOK)
	expected := `{"games":[` +
		`{"updated_at":"2021-08-08T20:36:03Z","click_score":20},` +
		`{"updated_at":"2021-08-08T20:36:03Z","click_score":7},` +
		`{"updated_at":"2021-08-08T21:36:03Z","click_score":7}]}`
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), expected)
	}
}

func Test_Scoreboard_Empty(t *testing.T) {
	setUp()

	expectListGames(10, sqlmock.NewRows(gameColumns))

	scoreboard("")

	checkResponse(t, http.StatusOK)
	expected := `{"games":[]}`
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), expected)
	}
}

func Test_Scoreboard_WithValidCount(t *testing.T) {
	for _, count := range []int{1, 2, 99, 100} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			setUp()

			expectListGames(count, sqlmock.NewRows(gameColumns))

			scoreboard(fmt.Sprintf("?count=%d", count))

			checkResponse(t, http.StatusOK)
			if games := decodeGames(t); len(games) != 0 {
				t.Errorf("unexpected games: %v", games)
			}
		})
	}
}

func Test_Scoreboard_WithInvalidCount(t *testing.T) {
	for _, count := range []string{"0", "-1", "101", "1000", "abc", "1.5", ""} {
		t.Run(count, func(t *testing.T) {
			setUp()

			// No query is expected
			scoreboard("?count=" + count)

			checkResponse(t, http.StatusBadRequest)
			expected := `{"message":"Invalid count parameter"}`
			if rr.Body.String() != expected {
				t.Errorf("handler returned unexpected body: got %v want %v",
					rr.Body.String(), expected)
			}
		})
	}
}

func Test_Scoreboard_WithSelectFailure(t *testing.T) {
	setUp()

	dbmock.
		ExpectQuery(`^SELECT .*`).
		WillReturnError(fmt.Errorf("Unit Test Select error"))

	scoreboard("")

	checkResponse(t, http.StatusInternalServerError)
	expected := `{"message":"Failed to retrieve games"}`
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), expected)
	}
}
