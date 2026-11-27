package tests

import (
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
	"go-clicker/app/common"
	"go-clicker/app/game"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Creates an engine with the app routes and a fake DB
func createEngine(t *testing.T) (*gin.Engine, sqlmock.Sqlmock) {
	conn, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("could not create the fake db: %v", err)
	}
	gdb, _ := gorm.Open("sqlite3", conn)

	engine := gin.New()
	engine.Use(common.DBMiddleware(gdb))
	engine.Use(common.LocMiddleware(common.CreateLocalizationBundle()))
	game.RegisterRoutes(engine.Group("/v1"))
	return engine, mock
}

func Test_CreateGame_Path(t *testing.T) {
	for _, path := range []string{"/v1/game", "/v1/game/"} {
		t.Run(path, func(t *testing.T) {
			engine, mock := createEngine(t)

			mock.ExpectBegin()
			mock.
				ExpectExec(`INSERT INTO "games"`).
				WillReturnResult(sqlmock.NewResult(1, 1))
			mock.ExpectCommit()

			recorder := httptest.NewRecorder()
			engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, path, nil))

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
			if recorder.Code != http.StatusCreated {
				t.Errorf("wrong status code: got %v want %v (location %q)",
					recorder.Code, http.StatusCreated, recorder.Header().Get("Location"))
			}
		})
	}
}
