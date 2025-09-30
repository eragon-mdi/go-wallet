package service

import (
	"context"

	"github.com/eragon-mdi/wallet/internal/common/configs"
	cachewallet "github.com/eragon-mdi/wallet/internal/service/cache"
	serviceoperation "github.com/eragon-mdi/wallet/internal/service/operation"
	queueinternal "github.com/eragon-mdi/wallet/internal/service/queue"
	singleflightinternal "github.com/eragon-mdi/wallet/internal/service/single-flight"
	servicewallet "github.com/eragon-mdi/wallet/internal/service/wallet"
	"github.com/eragon-mdi/wallet/internal/transport"
	"go.uber.org/zap"
)

type Service interface {
	transport.Service
}

type service struct {
	servicewallet.WalletService
}

func New(rCtx context.Context, r Repository, cfg *configs.BussinesLogic, l *zap.SugaredLogger) Service {
	svc := &service{}

	singleFilgt := singleflightinternal.New()
	cache := cachewallet.New(cfg.CacheCapacity)

	os := serviceoperation.New(r, cfg, svc, l)

	queue := queueinternal.New(rCtx, os)
	os.SetQueue(queue)

	svc.WalletService = servicewallet.New(r, os, singleFilgt, cache, l)
	return svc
}

type Repository interface {
	servicewallet.Repository
	serviceoperation.Repository
}
