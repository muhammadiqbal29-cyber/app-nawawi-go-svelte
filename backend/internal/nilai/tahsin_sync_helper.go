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

const tahsinScopeLockStripes = 256

var tahsinScopeMutexes [tahsinScopeLockStripes]sync.Mutex

const tahsinScopeWhere = "siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?"

var tahsinHeaderConflictCols = []clause.Column{
	{Name: "siswa_id"},
	{Name: "sekolah_id"},
	{Name: "tahun_ajaran_id"},
	{Name: "semester_id"},
	{Name: "jenis_penilaian"},
	{Name: "mata_pelajaran"},
}

func lockTahsinScope(version string, scope tahsinScope) func() {
	h := fnv.New32a()
	_, _ = h.Write([]byte(version))
	_, _ = h.Write([]byte("|"))
	_, _ = h.Write([]byte(strconv.Itoa(scope.SiswaID)))
	_, _ = h.Write([]byte("|"))
	_, _ = h.Write([]byte(strconv.Itoa(scope.SekolahID)))
	_, _ = h.Write([]byte("|"))
	_, _ = h.Write([]byte(strconv.Itoa(scope.TahunAjaranID)))
	_, _ = h.Write([]byte("|"))
	_, _ = h.Write([]byte(strconv.Itoa(scope.SemesterID)))
	_, _ = h.Write([]byte("|"))
	_, _ = h.Write([]byte(scope.JenisPenilaian))
	_, _ = h.Write([]byte("|"))
	_, _ = h.Write([]byte(scope.MataPelajaran))

	stripe := h.Sum32() % tahsinScopeLockStripes
	mu := &tahsinScopeMutexes[stripe]
	mu.Lock()
	return mu.Unlock
}

func applyRowLockIfMySQL(tx *gorm.DB) *gorm.DB {
	if tx != nil && tx.Dialector != nil && tx.Dialector.Name() == "mysql" {
		return tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	return tx
}

func isRetryableTahsinDBErr(err error) bool {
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

// runTahsinTx serializes writes per (version, student scope) in-process and retries
// transient MySQL deadlock/lock/duplicate conflicts cleanly inside a transaction.
func runTahsinTx(version string, scope tahsinScope, fn func(tx *gorm.DB) error) error {
	unlock := lockTahsinScope(version, scope)
	defer unlock()

	const maxAttempts = 4
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err := database.DB.Transaction(fn); err != nil {
			lastErr = err
			if isRetryableTahsinDBErr(err) && attempt < maxAttempts-1 {
				time.Sleep(time.Duration(15*(attempt+1)) * time.Millisecond)
				continue
			}
			return err
		}
		return nil
	}
	return lastErr
}
