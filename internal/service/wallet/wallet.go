package servicewallet

import (
	"context"
	"time"

	"github.com/eragon-mdi/wallet/internal/domain"
	"github.com/go-faster/errors"
)

//go:generate mockery --name=WalletRepo --with-expecter --output=./mocks/wr --exported
type WalletRepo interface {
	CheckWallet(domain.WalletID) error
	IncreaseBalance(context.Context, domain.WalletID, domain.Money) (domain.Wallet, error)
	DecreaseBalance(context.Context, domain.WalletID, domain.Money) (domain.Wallet, error)
	GetBalance(domain.WalletID) (domain.Wallet, error)
}

//go:generate mockery --name=CachedWallets --with-expecter --output=./mocks/cw --exported
type CachedWallets interface {
	Update(domain.WalletID, domain.Wallet)
	Get(domain.WalletID) (domain.Wallet, error)
}

//go:generate mockery --name=SingleFlight --with-expecter --output=./mocks/sf --exported
type SingleFlight interface {
	Do(context.Context, domain.WalletID, func() error) error
	DoWithWallet(context.Context, domain.WalletID, func() (domain.Wallet, error)) (domain.Wallet, error)
}

//go:generate mockery --name=OperationService --with-expecter --output=./mocks/os --exported
type OperationService interface {
	SubmitBalanceChange(ctx context.Context, changeOper domain.ChangeBalanceOper) (domain.Operation, error)
}

func (ws *walletService) ChangeBalance(ctx context.Context, changedBalance domain.ChangeBalanceOper) (domain.Operation, error) {
	err := ws.singleFlight.Do(ctx, changedBalance.WalletId, func() error {
		return ws.repo.CheckWallet(changedBalance.WalletId)
	})
	if err != nil && errors.Is(err, domain.ErrNotFound) {
		return domain.Operation{}, errors.Wrap(domain.ErrNotFound, "service-wallet.ChangeBalance failed, cause not found wault")
	}

	return ws.operService.SubmitBalanceChange(ctx, changedBalance)
}

func (ws *walletService) GetBalance(ctx context.Context, id domain.WalletID) (wallet domain.Wallet, err error) {
	if cachedW, err := ws.cached.Get(id); err == nil {
		return cachedW, nil
	}

	wallet, err = ws.singleFlight.DoWithWallet(ctx, id, func() (domain.Wallet, error) {
		// бесконечный ретрай, лишь бы не вернуть 5ХХ ошибку, при этом соединение разорвётся по таймауту
		for ctx.Err() == nil {
			wallet, err = ws.repo.GetBalance(id)
			if err == nil {
				ws.cached.Update(id, wallet)
				return wallet, nil
			}

			if errors.Is(err, domain.ErrNotFound) {
				return domain.Wallet{}, errors.Wrap(domain.ErrNotFound, "service-wallet.GetBalance failed, cause not found wault")
			}

			select {
			case <-ctx.Done():
				return domain.Wallet{}, domain.ErrTimeout
			case <-time.After(100 * time.Millisecond):
			}
		}

		return domain.Wallet{}, domain.ErrTimeout
	})

	if err != nil {
		return domain.Wallet{}, err
	}

	return wallet, nil
}

func (ws *walletService) ApplyOperation(ctx context.Context, id domain.WalletID, opType domain.OperationType, amount domain.Money) (wal domain.Wallet, err error) {
	if opType.IsIncrease() {
		wal, err = ws.repo.IncreaseBalance(ctx, id, amount)
	} else {
		wal, err = ws.repo.DecreaseBalance(ctx, id, amount)
	}
	if err == nil {
		ws.cached.Update(wal.Id, wal)

		return wal, nil
	}

	switch {
	case errors.Is(err, domain.ErrNotFound):
		err = errors.Wrap(domain.ErrNotFound, "service-wallet.ApplyOperation failed, cause not found wault")
	case errors.Is(err, domain.ErrCantDecrease):
		err = errors.Wrap(domain.ErrCantDecrease, "service-wallet.ApplyOperation failed, cause not enough money")
	default:
		err = errors.Wrap(err, "service-wallet.ApplyOperation failed, cause internal")
	}

	return domain.Wallet{}, err
}
