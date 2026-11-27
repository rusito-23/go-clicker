package game

import (
	"github.com/jinzhu/gorm"
)

// ListGames -
// Lists the finished games, highest score first.
// Between equal scores, the game finished first comes first: a finished game
// is never updated again, so its last update is the time it finished.
func ListGames(db *gorm.DB, count int) ([]Model, error) {
	var games []Model
	err := db.
		Where("status = ?", Finished).
		Order("click_score DESC").
		Order("updated_at ASC").
		Order("id ASC").
		Limit(count).
		Find(&games).Error
	return games, err
}

// FindGameByExternalID -
// Search for a particular game
func FindGameByExternalID(db *gorm.DB, ExternalID string) (Model, error) {
	var game Model
	err := db.Where(Model{ExternalID: ExternalID}).First(&game).Error
	return game, err
}

// ClickGame -
// Adds one click to a game that is not finished and marks it as started.
// The check and the increment run in a single statement, so concurrent
// clicks are never lost and a finished game is never reopened.
// Returns false if the game was already finished.
func ClickGame(db *gorm.DB, game *Model) (bool, error) {
	result := db.Model(&Model{}).
		Where("id = ? AND status <> ?", game.ID, Finished).
		Updates(map[string]interface{}{
			"click_score": gorm.Expr("click_score + 1"),
			"status":      Started,
		})
	return result.RowsAffected > 0, result.Error
}

// FinishGame -
// Marks a game as finished, unless it already is.
// Only the status changes, so a finished game keeps the time it finished
// as its last update.
func FinishGame(db *gorm.DB, game *Model) error {
	return db.Model(&Model{}).
		Where("id = ? AND status <> ?", game.ID, Finished).
		Update("status", Finished).Error
}

// InsertGame -
// Inserts a new game into the database
func InsertGame(db *gorm.DB, game *Model) error {
	return db.Create(game).Error
}

// SaveGame -
// Updates the game into the DB
func SaveGame(db *gorm.DB, game *Model) error {
	return db.Save(game).Error
}
