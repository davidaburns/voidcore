package cron

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/davidaaronburns/voidcore/internal/logger"
)

type PeriodicJob struct {
	ticker *time.Ticker
	job    func(context.Context)
	cancel context.CancelFunc
}

type PeriodicJobManager struct {
	Jobs map[string]*PeriodicJob
	log  *logger.Logger
	mu   sync.Mutex
	wg   sync.WaitGroup
	ctx context.Context
}

func NewPeriodicJobManager(log *logger.Logger, ctx context.Context) *PeriodicJobManager {
	return &PeriodicJobManager{
		Jobs: make(map[string]*PeriodicJob),
		log:  log,
		ctx: ctx,
	}
}

func (jm *PeriodicJobManager) StartJob(name string, interval time.Duration, job func(context.Context)) error {
	jm.mu.Lock()
	defer jm.mu.Unlock()

	if _, exists := jm.Jobs[name]; exists {
		return fmt.Errorf("job %q already exists", name)
	}

	ctx, cancel := context.WithCancel(jm.ctx)
	pj := &PeriodicJob{
		ticker: time.NewTicker(interval),
		job:    job,
		cancel: cancel,
	}
	jm.Jobs[name] = pj

	jm.wg.Add(1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				jm.log.Errorf("job %q panicked: %v", name, r)
			}
		}()

		for {
			defer jm.wg.Done()
			defer pj.ticker.Stop()

			select {
			case <-pj.ticker.C:
				jm.runJob(jm.ctx, name, pj.job)
			case <-ctx.Done():
				return
			}
		}
	}()

	return nil
}

func (jm *PeriodicJobManager) StopJob(name string) error {
	jm.mu.Lock()
	job, exists := jm.Jobs[name]
	if !exists {
		return fmt.Errorf("job: %s does not exist", name)
	}

	delete(jm.Jobs, name)
	jm.mu.Unlock()

	job.cancel()
	return nil
}

func (jm *PeriodicJobManager) StopAllJobs() {
	jm.mu.Lock()
	for _, job := range jm.Jobs {
		job.cancel()
	}

	jm.Jobs = make(map[string]*PeriodicJob)
	jm.mu.Unlock()

	jm.wg.Wait()
}

func (jm *PeriodicJobManager) runJob(ctx context.Context, name string, job func(context.Context)) {
	defer func() {
		if r := recover(); r != nil {
			jm.log.Errorf("job %q panicked: %v", name, r)
		}
	}()

	job(ctx)
}
