package sqlrepo

import (
	"context"
	"database/sql"
	"errors"

	sqlstore "github.com/eragon-mdi/go-playground/storage/sql"
	"github.com/eragon-mdi/wallet/internal/service"
)

type SqlRepo interface {
	service.Repository
}

type sqlRepo struct {
	s sqlstore.Storage
}

func New(s sqlstore.Storage) SqlRepo {
	return &sqlRepo{
		s: s,
	}
}

var (
	ErrFailedQuery        = errors.New("repo: failed query")
	ErrFailedExec         = errors.New("repo: failed exec")
	ErrFailedScan         = errors.New("repo: failed to scan row")
	ErrFailedAffectedRows = errors.New("repo: failed to get number of affected rows")
	ErrFailedStartTX      = errors.New("repo: failed to start tx")
	ErrFailedCommitTX     = errors.New("repo: failed to commit tx")
	ErrFailedRollbackTX   = errors.New("repo: failed rollback tx")
	ErrRowsIterations     = errors.New("repo: rows iteration error")
)

func (sr *sqlRepo) beginTxLvlReadCommited(ctx context.Context) (*sql.Tx, error) {
	return sr.s.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
}
