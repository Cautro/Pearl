package channel

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	"mmk/service/message/internal/features/message"
)

var (
	ErrWorkerPoolClosed = errors.New("message worker pool is shutting down")
	ErrWorkerQueueFull  = errors.New("message worker queue is full")
)

// SendMessageJob is an owned description of one incoming message command.
// It deliberately contains no MRC callback context: ChannelContext is valid
// only while the native callback is running.
type SendMessageJob struct {
	UserID       int64
	ConnectionID uint32
	ReqID        uint32
	ChatID       int64
	Input        message.CreateMessageDTO
}

// SendMessageProcessor performs the business operation represented by a job.
// Implementations must pass ctx to every blocking dependency they call.
type SendMessageProcessor interface {
	ProcessSendMessage(ctx context.Context, job SendMessageJob) error
}

// SendMessageProcessorFunc adapts a function to SendMessageProcessor.
type SendMessageProcessorFunc func(context.Context, SendMessageJob) error

func (f SendMessageProcessorFunc) ProcessSendMessage(
	ctx context.Context,
	job SendMessageJob,
) error {
	return f(ctx, job)
}

// WorkerPool bounds the number of concurrently processed send-message jobs.
// The queue is in-memory and bounded; PostgreSQL remains the source of truth.
type WorkerPool struct {
	jobs       chan SendMessageJob
	processor  SendMessageProcessor
	logger     *slog.Logger
	jobTimeout time.Duration

	// submitMu prevents Submit from racing with close(jobs).
	submitMu  sync.RWMutex
	accepting bool

	workCtx context.Context
	cancel  context.CancelFunc

	workers sync.WaitGroup
	done    chan struct{}
}

// NewWorkerPool starts workerCount workers immediately.
// queueCapacity is the number of waiting jobs, not the number of workers.
// jobTimeout bounds each job; a non-positive timeout is rejected.
func NewWorkerPool(
	workerCount int,
	queueCapacity int,
	jobTimeout time.Duration,
	processor SendMessageProcessor,
	logger *slog.Logger,
) (*WorkerPool, error) {
	if workerCount <= 0 {
		return nil, fmt.Errorf("worker count must be greater than zero")
	}
	if queueCapacity < 0 {
		return nil, fmt.Errorf("queue capacity cannot be negative")
	}
	if jobTimeout <= 0 {
		return nil, fmt.Errorf("job timeout must be greater than zero")
	}
	if processor == nil {
		return nil, fmt.Errorf("message processor is required")
	}
	if logger == nil {
		logger = slog.Default()
	}

	workCtx, cancel := context.WithCancel(context.Background())
	pool := &WorkerPool{
		jobs:       make(chan SendMessageJob, queueCapacity),
		processor:  processor,
		logger:     logger,
		jobTimeout: jobTimeout,
		accepting:  true,
		workCtx:    workCtx,
		cancel:     cancel,
		done:       make(chan struct{}),
	}

	pool.workers.Add(workerCount)
	for range workerCount {
		go pool.worker()
	}

	go func() {
		pool.workers.Wait()
		pool.cancel()
		close(pool.done)
	}()

	return pool, nil
}

func (p *WorkerPool) Submit(job SendMessageJob) error {
	if p == nil {
		return ErrWorkerPoolClosed
	}

	p.submitMu.RLock()
	defer p.submitMu.RUnlock()

	if !p.accepting {
		return ErrWorkerPoolClosed
	}

	select {
	case p.jobs <- job:
		return nil
	default:
		return ErrWorkerQueueFull
	}
}

func (p *WorkerPool) worker() {
	defer p.workers.Done()

	for {
		if p.workCtx.Err() != nil {
			return
		}

		select {
		case <-p.workCtx.Done():
			return
		case job, ok := <-p.jobs:
			if !ok {
				return
			}
			if p.workCtx.Err() != nil {
				return
			}
			p.process(job)
		}
	}
}

func (p *WorkerPool) process(job SendMessageJob) {
	ctx, cancel := context.WithTimeout(p.workCtx, p.jobTimeout)
	defer cancel()

	err := p.invoke(ctx, job)
	if err == nil {
		return
	}

	p.logger.Error(
		"message job failed",
		"user_id", job.UserID,
		"chat_id", job.ChatID,
		"connection_id", job.ConnectionID,
		"req_id", job.ReqID,
		"error", err,
	)
}

func (p *WorkerPool) invoke(ctx context.Context, job SendMessageJob) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("message processor panic: %v\n%s", recovered, debug.Stack())
		}
	}()

	return p.processor.ProcessSendMessage(ctx, job)
}

func (p *WorkerPool) Shutdown(ctx context.Context) error {
	if p == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}

	p.submitMu.Lock()
	if p.accepting {
		p.accepting = false
		close(p.jobs)
	}
	p.submitMu.Unlock()

	select {
	case <-p.done:
		return nil
	case <-ctx.Done():
		p.cancel()
		return ctx.Err()
	}
}

func (p *WorkerPool) Wait(ctx context.Context) error {
	if p == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}

	select {
	case <-p.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *WorkerPool) Done() <-chan struct{} {
	if p == nil {
		return nil
	}
	return p.done
}

func (p *WorkerPool) QueueLen() int {
	if p == nil {
		return 0
	}
	return len(p.jobs)
}

func (p *WorkerPool) QueueCapacity() int {
	if p == nil {
		return 0
	}
	return cap(p.jobs)
}
