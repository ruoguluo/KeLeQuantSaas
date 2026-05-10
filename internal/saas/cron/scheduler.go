// Package cron implements the periodic scheduler for strategy tick execution.
package cron

import (
	"context"
	"sync"
	"time"

	robfigcron "github.com/robfig/cron/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/instance"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/store"
)

// Scheduler runs strategy ticks on a cron schedule.
type Scheduler struct {
	cron    *robfigcron.Cron
	db      *gorm.DB
	manager *instance.Manager
	logger  *zap.Logger
}

// NewScheduler creates a new cron Scheduler.
func NewScheduler(db *gorm.DB, manager *instance.Manager, logger *zap.Logger) *Scheduler {
	return &Scheduler{
		cron:    robfigcron.New(robfigcron.WithSeconds()),
		db:      db,
		manager: manager,
		logger:  logger,
	}
}

// Start adds the tick job and starts the cron scheduler.
func (s *Scheduler) Start() {
	_, err := s.cron.AddFunc("0 * * * * *", s.tickAll)
	if err != nil {
		s.logger.Fatal("failed to add cron job", zap.Error(err))
	}
	s.cron.Start()
	s.logger.Info("cron scheduler started (tick every minute)")
}

// Stop gracefully stops the cron scheduler.
func (s *Scheduler) Stop() context.Context {
	return s.cron.Stop()
}

// tickAll queries all RUNNING instances and ticks each in a goroutine.
func (s *Scheduler) tickAll() {
	var instances []store.StrategyInstance
	if err := s.db.Where("status = ?", "RUNNING").Find(&instances).Error; err != nil {
		s.logger.Error("failed to query running instances", zap.Error(err))
		return
	}

	if len(instances) == 0 {
		return
	}

	s.logger.Debug("ticking instances", zap.Int("count", len(instances)))

	ctx, cancel := context.WithTimeout(context.Background(), 55*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	for i := range instances {
		inst := instances[i] // capture loop variable
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.manager.Tick(ctx, &inst); err != nil {
				s.logger.Error("tick failed",
					zap.Uint("instance_id", inst.ID),
					zap.Error(err),
				)
			}
		}()
	}
	wg.Wait()
}
