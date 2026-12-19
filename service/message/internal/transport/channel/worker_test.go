package channel

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"mmk/service/message/internal/features/message"
)

func TestWorkerPoolProcessesAcceptedJobsAndDrainsOnShutdown(t *testing.T) {
	var processed atomic.Int64
	processor := SendMessageProcessorFunc(func(ctx context.Context, job SendMessageJob) error {
		if job.UserID <= 0 {
			t.Errorf("unexpected user ID: %d", job.UserID)
		}
		processed.Add(1)
		return nil
	})

	pool, err := NewWorkerPool(2, 8, time.Second, processor, nil)
	if err != nil {
		t.Fatalf("NewWorkerPool: %v", err)
	}

	const jobs = 6
	for i := 0; i < jobs; i++ {
		err := pool.Submit(SendMessageJob{
			UserID: 1,
			ChatID: int64(i + 1),
			Input:  message.CreateMessageDTO{Content: "hello"},
		})
		if err != nil {
			t.Fatalf("Submit(%d): %v", i, err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := pool.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	if got := processed.Load(); got != jobs {
		t.Fatalf("processed %d jobs, want %d", got, jobs)
	}

	if err := pool.Submit(SendMessageJob{}); !errors.Is(err, ErrWorkerPoolClosed) {
		t.Fatalf("Submit after shutdown = %v, want ErrWorkerPoolClosed", err)
	}
}

func TestWorkerPoolReturnsQueueFullWithoutBlocking(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	processor := SendMessageProcessorFunc(func(ctx context.Context, job SendMessageJob) error {
		select {
		case <-started:
		default:
			close(started)
		}
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})

	pool, err := NewWorkerPool(1, 1, time.Second, processor, nil)
	if err != nil {
		t.Fatalf("NewWorkerPool: %v", err)
	}

	if err := pool.Submit(SendMessageJob{UserID: 1}); err != nil {
		t.Fatalf("submit first job: %v", err)
	}

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("worker did not start processing")
	}

	if err := pool.Submit(SendMessageJob{UserID: 1}); err != nil {
		t.Fatalf("submit queued job: %v", err)
	}
	if err := pool.Submit(SendMessageJob{UserID: 1}); !errors.Is(err, ErrWorkerQueueFull) {
		t.Fatalf("third Submit = %v, want ErrWorkerQueueFull", err)
	}

	close(release)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := pool.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
}

func TestWorkerPoolShutdownTimeoutCancelsProcessor(t *testing.T) {
	started := make(chan struct{})
	processor := SendMessageProcessorFunc(func(ctx context.Context, job SendMessageJob) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	})

	pool, err := NewWorkerPool(1, 1, time.Hour, processor, nil)
	if err != nil {
		t.Fatalf("NewWorkerPool: %v", err)
	}
	if err := pool.Submit(SendMessageJob{UserID: 1}); err != nil {
		t.Fatalf("Submit: %v", err)
	}

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("worker did not start processing")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := pool.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Shutdown = %v, want context deadline exceeded", err)
	}

	waitCtx, waitCancel := context.WithTimeout(context.Background(), time.Second)
	defer waitCancel()
	if err := pool.Wait(waitCtx); err != nil {
		t.Fatalf("Wait after cancellation: %v", err)
	}
}
