package database

import (
	"siakad-nawawi-be/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// LockSiswaForUpdate serializes changes to a student's violation and iqob ledger.
// Call it inside a transaction before reading or writing ledger entries.
func LockSiswaForUpdate(tx *gorm.DB, siswaID int) error {
	var siswa models.Siswa
	return tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Select("id").
		First(&siswa, siswaID).Error
}
