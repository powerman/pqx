package pqx_test

import (
	"context"
	"database/sql"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/powerman/check"

	"github.com/powerman/pqx"
)

func TestSerialize(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	cfg, cleanup, err := pqx.EnsureTempDB(t.Context(), t.Name(), testConfig(t))
	t.Nil(err, "check "+envURL)
	t.Cleanup(func() { t.Nil(cleanup()) })
	db, err := sqlx.Open("pqx", cfg.FormatDSN())
	t.Nil(err)
	t.Cleanup(func() { t.Nil(db.Close()) })

	_, err = db.ExecContext(t.Context(), `CREATE TABLE serialize (class INT, value INT)`)
	t.Nil(err)
	_, err = db.ExecContext(t.Context(), `INSERT INTO serialize (class, value) VALUES (1,10),(1,20),(2,100),(2,200)`)
	t.Nil(err)

	var runs int32
	errc := make(chan error, 2)
	go func() {
		errc <- pqx.Serialize(func() error { atomic.AddInt32(&runs, 1); return conflict(t.Context(), db, 1) })
	}()
	go func() {
		errc <- pqx.Serialize(func() error { atomic.AddInt32(&runs, 1); return conflict(t.Context(), db, 2) })
	}()
	t.Nil(<-errc)
	t.Nil(<-errc)
	t.Greater(runs, 2)

	type row struct {
		Class int `db:"class"`
		Value int `db:"value"`
	}
	rows := []row{}
	t.Nil(db.Select(&rows, `SELECT class, value FROM serialize`))
	t.Equal(rows[len(rows)-1].Value, 330)
}

func conflict(ctx context.Context, db *sqlx.DB, class int) (err error) {
	var sum int
	tx, err := db.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err == nil {
		defer tx.Rollback()
		err = tx.Get(&sum, `SELECT SUM(value) FROM serialize WHERE class=$1`, class)
	}
	if err == nil {
		time.Sleep(time.Second / 10)
		_, err = tx.ExecContext(ctx, `INSERT INTO serialize (class,value) VALUES ($1,$2)`, 3-class, sum)
	}
	if err == nil {
		err = tx.Commit()
	}
	return err
}
