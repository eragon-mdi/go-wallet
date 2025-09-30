package cachewallet

import (
	"github.com/eragon-mdi/wallet/internal/domain"
	servicewallet "github.com/eragon-mdi/wallet/internal/service/wallet"
	lru "github.com/hashicorp/golang-lru"
)

type CacheWallet interface {
	servicewallet.CachedWallets
}

type cacheWallet struct {
	c *lru.Cache
}

func New(capacity int) CacheWallet {
	if capacity < 10 {
		capacity = 10
	}

	c, _ := lru.New(capacity)

	return &cacheWallet{
		c: c,
	}
}

func (cw *cacheWallet) Update(id domain.WalletID, wallet domain.Wallet) {
	_ = cw.c.Add(id, wallet)
}

func (cw *cacheWallet) Get(id domain.WalletID) (domain.Wallet, error) {
	walletInterafce, ok := cw.c.Get(id)
	if !ok {
		return domain.Wallet{}, domain.ErrNotFound
	}

	wallet, ok := walletInterafce.(domain.Wallet)
	if !ok {
		return domain.Wallet{}, domain.ErrNotFound
	}

	return wallet, nil
}
