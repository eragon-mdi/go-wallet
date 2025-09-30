package sqlrepo

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/eragon-mdi/wallet/internal/domain"
)

const (
	checkWalletFailedInfo  = "CheckWallet failed"
	getWalletFailedInfo    = "GetBalance failed"
	changeWalletFailedInfo = "changeBalance failed"
)

func (r *sqlRepo) CheckWallet(id domain.WalletID) error {
	var exists bool
	row := r.s.QueryRow(
		checkWallet,
		id.String(),
	)
	if err := row.Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			return domain.ErrNotFound
		}
		return fmt.Errorf("%s: %w", checkWalletFailedInfo, ErrFailedScan)
	}

	if !exists {
		return domain.ErrNotFound
	}

	return nil
}

func (r *sqlRepo) GetBalance(id domain.WalletID) (domain.Wallet, error) {
	var w domain.Wallet
	row := r.s.QueryRow(
		getBalance,
		id.String(),
	)

	if err := row.Scan(&w.Id, &w.Balance, &w.LastUpdate); err != nil {
		if err == sql.ErrNoRows {
			return domain.Wallet{}, domain.ErrNotFound
		}
	}

	return w, nil
}

func (r *sqlRepo) DecreaseBalance(ctx context.Context, id domain.WalletID, amount domain.Money) (domain.Wallet, error) {
	return r.changeBalance(ctx, id, amount, txDecreaseBalance)
}

func (r *sqlRepo) IncreaseBalance(ctx context.Context, id domain.WalletID, amount domain.Money) (domain.Wallet, error) {
	return r.changeBalance(ctx, id, amount, txIncreaseBalance)
}

func (r *sqlRepo) changeBalance(ctx context.Context, id domain.WalletID, amount domain.Money, query string) (domain.Wallet, error) {
	tx, err := r.beginTxLvlReadCommited(ctx)
	if err != nil {
		return domain.Wallet{}, fmt.Errorf("%s: %w", changeWalletFailedInfo, ErrFailedStartTX)
	}
	defer func() {
		if err == nil {
			_ = tx.Commit()
		} else {
			_ = tx.Rollback()
		}
	}()

	var w domain.Wallet
	err = tx.QueryRowContext(ctx, query, id.String(), amount.Int()).Scan(&w.Id, &w.Balance, &w.LastUpdate)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Wallet{}, domain.ErrCantDecrease
		}
		return domain.Wallet{}, fmt.Errorf("%s: %w", changeWalletFailedInfo, ErrFailedExec)
	}

	return w, nil
}

// Another realisation
// func (r *sqlRepo) changeBalance(ctx context.Context, id domain.WalletID, amount domain.Money, query string) (_ domain.Wallet, err error) {
// 	tx, err := r.beginTxLvlReadCommited(ctx)
// 	if err != nil {
// 		return domain.Wallet{}, fmt.Errorf("%s: %w", changeWalletFailedInfo, ErrFailedStartTX)
// 	}
// 	defer func() {
// 		if err == nil {
// 			_ = tx.Commit()
// 		} else {
// 			_ = tx.Rollback()
// 		}
// 	}()

// 	var balance int64
// 	row := tx.QueryRow(
// 		txChangeBalanceStartSelectForUpdate,
// 		id.String(),
// 	)
// 	if err = row.Scan(&balance); err != nil {
// 		if err == sql.ErrNoRows {
// 			return domain.Wallet{}, domain.ErrNotFound
// 		}
// 		return domain.Wallet{}, fmt.Errorf("%s: %w", changeWalletFailedInfo, ErrFailedScan)
// 	}

// 	_, err = tx.Exec(
// 		query,
// 		id.String(),
// 		amount.Int(),
// 	)
// 	if err != nil {
// 		return domain.Wallet{}, fmt.Errorf("%s: %w", changeWalletFailedInfo, ErrFailedExec)
// 	}

// 	var w domain.Wallet
// 	row = tx.QueryRow(
// 		txChangeBalanceEnd,
// 		id.String(),
// 	)
// 	if err = row.Scan(
// 		&w.Id, &w.Balance, &w.LastUpdate); err != nil {
// 		return domain.Wallet{}, fmt.Errorf("%s: %w", changeWalletFailedInfo, ErrFailedScan)
// 	}

// 	return w, err
// }
