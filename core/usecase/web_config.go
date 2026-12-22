package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

func (s Services) applyWebConfig(ctx context.Context, service *boundary.Service, input domain.ServiceInput) error {
	status, err := s.Processes.Status(ctx, input.ID)
	if err != nil {
		return err
	}
	if status.State != "running" {
		return s.start(ctx, service, input)
	}
	plan, err := service.Plan(input)
	if err != nil {
		return err
	}
	for _, port := range plan.ExtraPorts {
		if port.Port > 0 && port.Port < 1024 {
			return fmt.Errorf("privileged service ports require the sudo adapter")
		}
	}
	return s.Files.UpdateConfig(ctx, plan, func(changed bool) error {
		if plan.ReloadCheck != nil {
			if !changed && len(plan.ExtraPorts) == 0 {
				return nil
			}
			// Certificate files can be renewed without changing a listener's config.
			return s.reloadWebConfig(ctx, plan, status)
		}
		if !changed {
			return nil
		}
		if err := s.Processes.Stop(ctx, input.ID, service.Stop); err != nil {
			return err
		}
		return s.start(ctx, service, input)
	})
}

func (s Services) reloadWebConfig(ctx context.Context, plan domain.ServicePlan, status domain.Status) error {
	reloader, ok := s.Processes.(boundary.ProcessReloader)
	if !ok {
		return fmt.Errorf("process reload is unavailable")
	}
	if err := reloader.Reload(ctx, status.Instance); err != nil {
		return err
	}
	probe, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	err := s.waitUntilReady(probe, plan, status.Instance, status.PID)
	if err != nil {
		if tail, tailErr := s.Files.LogTail(ctx, status.Instance, 20); tailErr == nil && tail != "" {
			err = fmt.Errorf("%w\n%s", err, tail)
		}
	}
	return err
}

func (s Services) waitUntilReady(ctx context.Context, plan domain.ServicePlan, id domain.InstanceID, pid int) error {
	return s.Ready.Wait(ctx, plan, func(ctx context.Context) error {
		now, err := s.Processes.Status(ctx, id)
		if err != nil {
			return err
		}
		if now.State != "running" || now.PID != pid {
			return fmt.Errorf("%s exited before readiness", id)
		}
		return nil
	})
}
