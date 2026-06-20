package scheduler

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/go-co-op/gocron/v2"
)

type Scheduler struct {
	shed   gocron.Scheduler
	logger *slog.Logger
	check  func()
}

func New(logger *slog.Logger, check func()) (*Scheduler, error) {
	s, err := gocron.NewScheduler()
	if err != nil {
		return nil, fmt.Errorf("gocron new scheduler: %w", err)
	}

	return &Scheduler{shed: s, logger: logger, check: check}, nil

}
func (sh *Scheduler) Start(interval time.Duration) error {
	_, err := sh.shed.NewJob(
		gocron.DurationJob(interval),
		gocron.NewTask(sh.checkAll),
	)
	if err != nil {
		return err
	}
	sh.shed.Start()
	sh.logger.Info("scheduler started", slog.Duration("interval", interval))
	return nil
}

func (sh *Scheduler) Stop() error {
	return sh.shed.Shutdown()
}

func (sh *Scheduler) checkAll() {
	if sh.check != nil {
		sh.check()
	}
}
