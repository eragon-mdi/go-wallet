package sqlrepo

import (
	"fmt"

	"github.com/eragon-mdi/wallet/internal/domain"
)

const (
	saveOperationFailedInfo   = "SaveOperation failed"
	upsertOperationFailedInfo = "UpsertOperation failed"
)

func (r *sqlRepo) SaveOperation(op domain.Operation) error {
	_, err := r.s.Exec(
		saveOperation,
		op.IdF.String(),
		op.WalletIdF.String(),
		op.TypeF.String(),
		op.AmountF.Int(),
		op.StatusF.String(),
		op.CreatedAtF,
		op.CompletedAtF,
		op.BalanceAfterF.Int(),
	)
	if err != nil {
		return fmt.Errorf("%s: %w", saveOperationFailedInfo, ErrFailedExec)
	}
	return nil
}

func (r *sqlRepo) UpsertOperation(id domain.OperationID, op domain.Operation) error {
	_, err := r.s.Exec(
		upsertOperation,
		id.String(),
		op.WalletIdF.String(),
		op.TypeF.String(),
		op.AmountF.Int(),
		op.StatusF.String(),
		op.CreatedAtF,
		op.CompletedAtF,
		op.BalanceAfterF.Int(),
	)
	if err != nil {
		return fmt.Errorf("%s: %w", upsertOperationFailedInfo, ErrFailedExec)
	}
	return nil
}
