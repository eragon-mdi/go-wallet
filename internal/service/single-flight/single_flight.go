package singleflightinternal

import (
	"context"

	"github.com/eragon-mdi/wallet/internal/domain"
	servicewallet "github.com/eragon-mdi/wallet/internal/service/wallet"
	singleflight "github.com/eragon-mdi/wallet/pkg/single-flight"
)

type SingleFilgtInternal interface {
	servicewallet.SingleFlight
}

type singleFilgtInternal struct {
	singleflight.SingleFlight[domain.WalletID, domain.Wallet]
}

func New() SingleFilgtInternal {
	return &singleFilgtInternal{
		SingleFlight: singleflight.New[domain.WalletID, domain.Wallet](),
	}
}

func (sf *singleFilgtInternal) Do(ctx context.Context, id domain.WalletID, f func() error) error {
	fullFunc := func() (domain.Wallet, error) {
		return domain.Wallet{}, f()
	}

	_, _, err := sf.SingleFlight.Do(ctx, id, fullFunc)
	return err
}

func (sf *singleFilgtInternal) DoWithWallet(
	ctx context.Context,
	id domain.WalletID,
	f func() (domain.Wallet, error),
) (domain.Wallet, error) {
	_, wallet, err := sf.SingleFlight.Do(ctx, id, f)
	return wallet, err
}
