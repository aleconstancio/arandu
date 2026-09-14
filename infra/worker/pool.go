package worker

import (
	"context"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"
)

// Task is a unit of work that can be submitted to a Pool.
type Task func(ctx context.Context) error

// PoolOption configures a Pool.
type PoolOption func(*Pool)

// PoolTimeout sets the per-task execution timeout. Default is 5 minutes.
func PoolTimeout(d time.Duration) PoolOption {
	return func(p *Pool) { p.timeout = d }
}

// PoolLogger sets the logger for the pool.
func PoolLogger(l *slog.Logger) PoolOption {
	return func(p *Pool) { p.logger = l }
}

// Pool is a generic async executor with configurable concurrency and queue size.
// Tasks are executed concurrently by a fixed set of workers. Submitting to a
// full queue or a shutting-down pool drops the task without blocking.
//
// Usage:
//
//	pool := worker.NewPool("my-pool", 4, 100)
//	defer pool.Shutdown()
//	pool.Submit(func(ctx context.Context) error {
//	    // do work
//	    return nil
//	})
type Pool struct {
	name     string
	tasks    chan Task
	wg       sync.WaitGroup
	ctx      context.Context
	cancel   context.CancelFunc
	mu       sync.Mutex
	shutdown bool
	timeout  time.Duration
	logger   *slog.Logger
}

// NewPool creates a Pool with the given name, concurrency (number of worker
// goroutines), and queueSize (max buffered tasks). Workers start immediately.
func NewPool(name string, concurrency, queueSize int, opts ...PoolOption) *Pool {
	ctx, cancel := context.WithCancel(context.Background())
	p := &Pool{
		name:    name,
		tasks:   make(chan Task, queueSize),
		ctx:     ctx,
		cancel:  cancel,
		timeout: 5 * time.Minute,
		logger:  slog.Default().With("pool", name),
	}
	for _, opt := range opts {
		opt(p)
	}
	for i := 0; i < concurrency; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
	p.logger.Info("pool started", "concurrency", concurrency, "queueSize", queueSize)
	return p
}

func (p *Pool) worker(id int) {
	defer p.wg.Done()
	for {
		select {
		case task, ok := <-p.tasks:
			if !ok {
				return
			}
			p.safeRun(task)
		case <-p.ctx.Done():
			return
		}
	}
}

func (p *Pool) safeRun(task Task) {
	defer func() {
		if r := recover(); r != nil {
			p.logger.Error("task panic recovered", "panic", r, "stack", string(debug.Stack()))
		}
	}()

	ctx, cancel := context.WithTimeout(p.ctx, p.timeout)
	defer cancel()

	if err := task(ctx); err != nil {
		p.logger.Error("task failed", "error", err)
	}
}

// Submit enqueues a task for execution. Returns false if the pool is shutting
// down or the queue is full (non-blocking drop).
func (p *Pool) Submit(task Task) bool {
	p.mu.Lock()
	if p.shutdown {
		p.mu.Unlock()
		p.logger.Warn("pool shutdown in progress, dropping task")
		return false
	}
	select {
	case p.tasks <- task:
		p.mu.Unlock()
		return true
	default:
		p.mu.Unlock()
		p.logger.Warn("task queue full, dropping task")
		return false
	}
}

// Shutdown gracefully stops the pool. It prevents new submissions, cancels
// the internal context, closes the task channel, and waits for all workers
// to finish their current tasks.
func (p *Pool) Shutdown() {
	p.mu.Lock()
	p.shutdown = true
	p.cancel()
	close(p.tasks)
	p.mu.Unlock()
	p.wg.Wait()
	p.logger.Info("pool shut down")
}
