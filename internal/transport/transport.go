package transport

import (
	"github.com/eragon-mdi/wallet/internal/common/api"
	resttransport "github.com/eragon-mdi/wallet/internal/transport/http/rest"
	"go.uber.org/zap"
)

type transport struct {
	resttransport.RestTransport
}

func New(s Service, l *zap.SugaredLogger) api.Transport {
	return &transport{
		RestTransport: resttransport.New(s, l),
	}
}

type Service interface {
	resttransport.Service
}
