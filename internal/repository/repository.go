package repository

import (
	"github.com/eragon-mdi/wallet/internal/common/storage"
	sqlrepo "github.com/eragon-mdi/wallet/internal/repository/sql"
	"github.com/eragon-mdi/wallet/internal/service"
)

func New(s storage.Storage) service.Repository {
	return &repository{
		SqlRepo: sqlrepo.New(s.SQL()),
	}
}

type repository struct {
	sqlrepo.SqlRepo
}
