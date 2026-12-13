package nilai

import (
	"errors"
	"hash/fnv"
	"strconv"
	"strings"
	"sync"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"siakad-nawawi-be/internal/database"
)

const alquranScopeLockStripes = 256

var (
	alquranScopeMutexes [alquranScopeLockStripes]sync.Mutex
	sqliteTxMutex       sync.Mutex
)

const tahsinScopeWhere = "siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?"

var tahsinHeaderConflictCols = []clause.Column{
	{Name: "siswa_id"},
	{Name: "sekolah_id"},
	{Name: "tahun_ajaran_id"},
	{Name: "semester_id"},
	{Name: "jenis_penilaian"},
	{Name: "mata_pelajaran"},
}

func lockScopeKey(parts ...string) func() {
	h := fnv.New32a()
	for i, part := range parts {
		if i > 0 {
			_, _ = h.Write([]byte("|"))
		}
		_, _ = h.Write([]byte(part))
	}
	stripe := h.Sum32() % alquranScopeLockStripes
	mu := &alquranScopeMutexes[stripe]
	mu.Lock()
	return mu.Unlock
}

func lockTahsinScope(version string, scope tahsinScope) func() {
	return lockScopeKey(
		version,
		strconv.Itoa(scope.SiswaID),
		strconv.Itoa(scope.SekolahID),
		strconv.Itoa(scope.TahunAjaranID),
		strconv.Itoa(scope.SemesterID),
		scope.JenisPenilaian,
		scope.MataPelajaran,
	)
}

func applyRowLockIfMySQL(tx *gorm.DB) *gorm.DB {
	if tx != nil && tx.Dialector != nil && tx.Dialector.Name() == "mysql" {
		return tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	return tx
}

func isRetryableDBErr(err error) bool {
	if err == nil {
		return false
	}
	var mysqlErr *mysqldriver.MySQLError
	if errors.As(err, &mysqlErr) {
		switch mysqlErr.Number {
		case 1213, 1205, 1062:
			return true
		}
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "deadlock") ||
		strings.Contains(msg, "lock wait timeout") ||
		strings.Contains(msg, "duplicate entry") ||
		strings.Contains(msg, "database is locked") ||
		strings.Contains(msg, "database table is locked") ||
		strings.Contains(msg, "sqlite_busy") ||
		strings.Contains(msg, "unique constraint failed")
}

func isRetryableTahsinDBErr(err error) bool {
	return isRetryableDBErr(err)
}

// runScopedTx serializes writes per stripe key in-process and retries transient
// MySQL/SQLite lock or duplicate-key conflicts cleanly inside a transaction.
func runScopedTx(fn func(tx *gorm.DB) error, keyParts ...string) error {
	unlock := lockScopeKey(keyParts...)
	defer unlock()

	db := database.DB
	if db != nil && db.Dialector != nil && db.Dialector.Name() == "sqlite" {
		sqliteTxMutex.Lock()
		defer sqliteTxMutex.Unlock()
	}

	const maxAttempts = 6
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err := db.Transaction(fn); err != nil {
			lastErr = err
			if isRetryableDBErr(err) && attempt < maxAttempts-1 {
				time.Sleep(time.Duration(15+attempt*10) * time.Millisecond)
				continue
			}
			return err
		}
		return nil
	}
	return lastErr
}

// runTahsinTx serializes writes per (version, student scope) in-process and retries
// transient MySQL deadlock/lock/duplicate conflicts cleanly inside a transaction.
func runTahsinTx(version string, scope tahsinScope, fn func(tx *gorm.DB) error) error {
	return runScopedTx(
		fn,
		version,
		strconv.Itoa(scope.SiswaID),
		strconv.Itoa(scope.SekolahID),
		strconv.Itoa(scope.TahunAjaranID),
		strconv.Itoa(scope.SemesterID),
		scope.JenisPenilaian,
		scope.MataPelajaran,
	)
}
