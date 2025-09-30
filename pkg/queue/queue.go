package queue

import (
	"context"
	"errors"
	"fmt"
	"log"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

type OperationsQueue[Key comparable, T any] interface {
	Push(id Key, op T) int
	RegisterListener(id Key, idx int) (<-chan *result[T], error)
}

type Executer[T any] interface {
	Execute(ctx context.Context, op T) (T, error)
}

type opQueue[Key comparable, T any] struct {
	q            map[Key]*queue[Key, T]
	resListeners map[keyPair[Key]]chan *result[T]
	m            *sync.Mutex

	expectedRps int
	exec        Executer[T]
	rCtx        context.Context
}

type keyPair[Key comparable] struct {
	id  Key
	idx int
}

type result[T any] struct {
	Op  *T
	Err error
}

func New[Key comparable, T any](ctx context.Context, exe Executer[T], expectedRps int) OperationsQueue[Key, T] {
	if expectedRps < 10 {
		expectedRps = 10
	}

	return &opQueue[Key, T]{
		q:            make(map[Key]*queue[Key, T]),
		resListeners: make(map[keyPair[Key]]chan *result[T]),
		m:            &sync.Mutex{},
		expectedRps:  expectedRps,
		exec:         exe,
		rCtx:         ctx,
	}
}

type queue[Key comparable, T any] struct {
	id           Key
	count        *atomic.Int32
	operations   chan *operation[T]
	isOverflowed bool
	overflow     *queue[Key, T]
	m            *sync.Mutex
}

type operation[T any] struct {
	data *T
	idx  int
}

func newOperation[T any](data *T, idx int) *operation[T] {
	return &operation[T]{
		data: data,
		idx:  idx,
	}
}

func newQueue[Key comparable, T any](id Key, expectedRps int) *queue[Key, T] {
	count := &atomic.Int32{}
	count.Store(1)

	return &queue[Key, T]{
		id:           id,
		count:        count,
		operations:   make(chan *operation[T], expectedRps),
		isOverflowed: false,
		overflow:     nil,
		m:            &sync.Mutex{},
	}
}

func (oq *opQueue[Key, T]) removeNonBlock(id Key) {
	_, ok := oq.q[id]
	if !ok {
		return
	}

	delete(oq.q, id)
}

func (oq *opQueue[Key, T]) newQueueWithGoWorker(id Key) *queue[Key, T] {
	q := newQueue[Key, T](id, oq.expectedRps)

	var worker func()
	worker = func() {
		defer func() {
			if r := recover(); r != nil { // если реализация Executer дропнется то нужно востановить воркера
				log.Printf("PANIC: %v\n%s", r, debug.Stack())
				go worker()
			}
		}()

		q := q
		tickerDuration := time.Millisecond * 100

		ticker := time.NewTicker(tickerDuration)
		defer ticker.Stop()

		execAndSaveRes := func(op *operation[T]) {
			if oq.exec == nil {
				oq.resInListenerNonBlock(id, op.idx, &result[T]{Op: nil, Err: errors.New("no executer")})
				return
			}
			opCompleted, err := oq.exec.Execute(oq.rCtx, *op.data)
			oq.resInListenerNonBlock(id, op.idx, &result[T]{
				Op:  &opCompleted,
				Err: err,
			})
		}

		for {
			select {
			case <-oq.rCtx.Done():
				return

			case op := <-q.operations:
				execAndSaveRes(op)

				// тикер дешевле по ресурсам в сравнении с time.After,
				// но его надо ресатать, так как может быть exec.Exec() > tickerDuration
				// а значит фейково попадём не туда
				ticker.Reset(tickerDuration)

			// если новых значений нигде нет, то завершается воркер, с удалением очереди из мапы
			// case <-time.After(time.Millisecond):
			case <-ticker.C:
				end := func() bool {
					oq.m.Lock()
					q.m.Lock()
					defer q.m.Unlock()
					defer oq.m.Unlock()

					// доп проверка в мьютексе
					select {
					case op := <-q.operations:
						execAndSaveRes(op)

						return false // break
					default:
					}

					// новых не, а старые обработаны? уничтожаем очередь
					// под мьюткесом, а значит пуши если и есть, то создадут новую очередь
					if q.overflow == nil {
						oq.removeNonBlock(id)

						return true
					}
					q = q.overflow // тут нужно опнимать, что в старый канал никто не будет больше писать, так как он был заполнен

					return false
				}()

				if end {
					return
				}
			}
		}
	}

	go worker()

	return q
}

func (q *queue[Key, T]) newOverflow() {
	q.isOverflowed = true
	q.overflow = &queue[Key, T]{
		id:           q.id,
		count:        q.count,
		operations:   make(chan *operation[T], cap(q.operations)),
		isOverflowed: false,
		overflow:     nil,
		m:            q.m,
	}
}

func (oq *opQueue[Key, T]) Push(id Key, op T) int {
	oq.ensureInit() // <- защита на случай неправильного создания
	oq.m.Lock()

	// если очереди с id ещё нет, то создать и запустить воркера на очередь
	q, ok := oq.q[id]
	if !ok {
		defer oq.m.Unlock()

		q = oq.newQueueWithGoWorker(id)
		oq.q[id] = q

		// блокировки не будет, так как очередь новая, мьютекс держим
		q.operations <- newOperation(&op, int(q.count.Load()))

		return int(q.count.Load())
	}

	q.m.Lock()
	oq.m.Unlock()

	// если очередь уже была то просто запушить новое значение в канал operations
	defer q.m.Unlock()

	for q.isOverflowed {
		q = q.overflow // если было переполнение, то пишем только в новую структуру, иначе нарушим порядок
		if q == nil {
			panic("кто-то сломал код...") // просто return не ок
		}
	}

	// если канал переполнен, то связываем продолжение очереди q.newOverflow()
	idx := int(q.count.Add(1))
	select {
	case q.operations <- newOperation(&op, idx):
		return idx
	default:
	}

	q.newOverflow()

	q.overflow.operations <- newOperation(&op, idx) // блокировки не будет, так как очередь новая, мьютекс держим

	return idx
}

func (oq *opQueue[Key, T]) RegisterListener(id Key, idx int) (<-chan *result[T], error) {
	oq.m.Lock()
	defer oq.m.Unlock()

	key := keyPair[Key]{id: id, idx: idx}
	if listener, ok := oq.resListeners[key]; ok {
		return listener, nil
	}

	q, ok := oq.q[key.id]
	if !ok {
		return nil, fmt.Errorf("no queue with this id: %v", key.id)
	}

	if int(q.count.Load()) < key.idx {
		return nil, fmt.Errorf("no task with this idx: %d", key.idx)
	}

	listener := make(chan *result[T], 1)
	oq.resListeners[key] = listener

	return listener, nil
}

// use only with mutex!
func (oq *opQueue[Key, T]) resInListenerNonBlock(id Key, idx int, res *result[T]) {
	key := keyPair[Key]{id: id, idx: idx}

	// никто не ждёт == скип
	listener, ok := oq.resListeners[key]
	if !ok {
		return
	}
	listener <- res

	delete(oq.resListeners, key)
	close(listener)
}

func (oq *opQueue[Key, T]) ensureInit() {
	if oq.q == nil {
		oq.q = make(map[Key]*queue[Key, T])
	}
	if oq.resListeners == nil {
		oq.resListeners = make(map[keyPair[Key]]chan *result[T])
	}
	if oq.m == nil {
		oq.m = &sync.Mutex{}
	}
}
