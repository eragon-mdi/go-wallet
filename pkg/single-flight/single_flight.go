package singleflight

import (
	"context"
	"sync"
)

type SingleFlight[IdType comparable, DomainType any] interface {
	Do(context.Context, IdType, func() (DomainType, error)) (shared bool, _ DomainType, _ error)
}

type singleFlight[IdType comparable, DomainType any] struct {
	waiters map[IdType]*waiter[IdType, DomainType]
	m       *sync.Mutex
}

func New[IdType comparable, DomainType any]() SingleFlight[IdType, DomainType] {
	return &singleFlight[IdType, DomainType]{
		waiters: make(map[IdType]*waiter[IdType, DomainType]),
		m:       &sync.Mutex{},
	}
}

type waiter[IdType comparable, DomainType any] struct {
	id     IdType
	done   chan struct{}
	result DomainType // done chan - защита
	cause  error
}

func newWaiter[IdType comparable, DomainType any](id IdType) *waiter[IdType, DomainType] {
	return &waiter[IdType, DomainType]{
		id:   id,
		done: make(chan struct{}),
	}
}

func (sf *singleFlight[IdType, DomainType]) Do(ctx context.Context, id IdType, do func() (DomainType, error)) (bool, DomainType, error) {
	sf.m.Lock()
	waiter, ok := sf.waiters[id]
	if !ok {
		waiter = newWaiter[IdType, DomainType](id)
		sf.waiters[id] = waiter
		sf.m.Unlock()

		defer func() {
			sf.m.Lock()
			delete(sf.waiters, id)
			sf.m.Unlock()
		}()
		defer close(waiter.done)

		waiter.result, waiter.cause = do()

		return false, waiter.result, waiter.cause
	}
	sf.m.Unlock()

	select {
	case <-ctx.Done():
		var nilT DomainType
		return true, nilT, context.Cause(ctx)
	case <-waiter.done:
		return true, waiter.result, waiter.cause
	}
}
