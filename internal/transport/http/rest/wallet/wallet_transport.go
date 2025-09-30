package wallettransport

import (
	"github.com/eragon-mdi/wallet/internal/common/api"
	"go.uber.org/zap"
)

type WalletTransport interface {
	api.WalletTransport
}

type walletTransport struct {
	s WalletService
	l *zap.SugaredLogger
}

func New(s WalletService, l *zap.SugaredLogger) WalletTransport {
	return &walletTransport{
		s: s,
		l: l,
	}
}
