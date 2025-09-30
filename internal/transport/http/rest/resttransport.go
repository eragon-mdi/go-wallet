package resttransport

import (
	"github.com/eragon-mdi/wallet/internal/common/api"
	wallettransport "github.com/eragon-mdi/wallet/internal/transport/http/rest/wallet"
	"go.uber.org/zap"
)

type RestTransport interface {
	api.RestTransport
}

type restTransport struct {
	wallettransport.WalletTransport
}

func New(s Service, l *zap.SugaredLogger) RestTransport {
	return &restTransport{
		WalletTransport: wallettransport.New(s, l),
	}
}

type Service interface {
	wallettransport.WalletService
}
