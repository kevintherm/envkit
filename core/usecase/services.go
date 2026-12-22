package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

type Services struct {
	Executable string
	Registry   boundary.Registry
	Discovery  boundary.Discovery
	Processes  boundary.ProcessRunner
	Ports      boundary.PortProbe
	Config     boundary.ConfigRepo
	Files      boundary.ServiceFiles
	Ready      boundary.Readiness
	CA         boundary.CertificateAuthority
	// Mkcert issues certificates for sites that select the mkcert authority.
	Mkcert boundary.ExternalIssuer
	// Provisioners run before Plan for the named modules.
	Provisioners map[string]boundary.Provisioner
	// FlyEnv and Importer copy FlyEnv's database data into envkit state.
	FlyEnv   boundary.FlyEnvData
	Importer boundary.DataImporter
}

func (s Services) Run(ctx context.Context, action string, targets []string, port uint16) ([]domain.ServiceResult, error) {
	return s.runBatch(ctx, action, targets, port, false, false)
}

func (s Services) runBatch(ctx context.Context, action string, targets []string, port uint16, skipRunning, failFast bool) ([]domain.ServiceResult, error) {
	results := make([]domain.ServiceResult, 0, len(targets))
	var combined error
	var skipReason string
	for _, target := range targets {
		if skipReason != "" {
			results = append(results, domain.ServiceResult{Target: target, Outcome: domain.Outcome{State: domain.Skipped, Reason: skipReason}})
			continue
		}
		id, err := s.run(ctx, action, target, port)
		outcome := domain.Outcome{State: domain.OK}
		switch {
		case skipRunning && errors.Is(err, domain.ErrAlreadyRunning):
			outcome = domain.Outcome{State: domain.Skipped, Reason: err.Error()}
		case err != nil:
			outcome = domain.Outcome{State: domain.Failed, Reason: err.Error()}
			combined = errors.Join(combined, fmt.Errorf("%s %s: %w", action, target, err))
			if failFast {
				skipReason = fmt.Sprintf("not started after %s failed", target)
			}
		}
		results = append(results, domain.ServiceResult{Target: target, ID: id, Outcome: outcome})
	}
	return results, combined
}

func (s Services) run(ctx context.Context, action, target string, port uint16) (domain.InstanceID, error) {
	if name, ok := strings.CutPrefix(target, domain.ProjectTarget); ok {
		if port != 0 {
			return "", fmt.Errorf("configure ports in the project profile")
		}
		return s.runProject(ctx, action, name)
	}
	name, rawVersion, explicit := strings.Cut(target, "@")
	module, err := s.Registry.Lookup(name)
	if err != nil {
		return "", err
	}
	service := module.Service
	if service == nil {
		return "", fmt.Errorf("%s has no service lifecycle yet", name)
	}
	doc, err := s.Config.Load(ctx)
	if err != nil {
		return "", err
	}
	settings, err := serviceSettings(doc["modules"], name)
	if err != nil {
		return "", err
	}
	if !explicit {
		rawVersion = settings.Version
	}
	if explicit && rawVersion == "" {
		return "", fmt.Errorf("missing version after @")
	}
	var requested domain.Version
	if rawVersion != "" {
		requested, err = domain.ParseVersion(rawVersion)
		if err != nil {
			return "", err
		}
	}
	id := domain.InstanceID(name)
	var install domain.Install
	if action != "stop" || (service.MultiVersion && requested == "") {
		install, err = s.selectInstall(ctx, module, requested)
		if err != nil {
			return "", err
		}
		requested = install.Version
	}
	if service.MultiVersion {
		id = domain.InstanceID(name + "-" + requested.MajorMinor())
	}
	if port == 0 {
		port = settings.Ports["main"]
	}
	if port == 0 {
		port = service.DefaultPort
	}
	if action != "stop" && port > 0 && port < 1024 {
		return id, fmt.Errorf("privileged service ports require the sudo adapter")
	}
	return id, s.Files.WithLock(ctx, id, func() error {
		switch action {
		case "stop":
			return s.Processes.Stop(ctx, id, service.Stop)
		case "restart":
			if err := s.Processes.Stop(ctx, id, service.Stop); err != nil {
				return err
			}
		case "apply":
			// A waiting site up must render the latest registered sites.
			doc, err = s.Config.Load(ctx)
			if err != nil {
				return err
			}
		case "start":
		default:
			return fmt.Errorf("unknown service action %q", action)
		}
		input, err := s.input(ctx, module, settings, doc, id, install, port)
		if err != nil {
			return err
		}
		if action == "apply" {
			return s.applyWebConfig(ctx, service, input)
		}
		return s.start(ctx, service, input)
	})
}

func (s Services) start(ctx context.Context, service *boundary.Service, input domain.ServiceInput) error {
	id := input.ID
	status, err := s.Processes.Status(ctx, id)
	if err != nil {
		return err
	}
	if status.State == "running" {
		return fmt.Errorf("%s %w (PID %d)", id, domain.ErrAlreadyRunning, status.PID)
	}
	plan, err := service.Plan(input)
	if err != nil {
		return err
	}
	for _, port := range append([]domain.PortSpec{plan.Port}, plan.ExtraPorts...) {
		if port.Port == 0 {
			continue
		}
		if port.Port < 1024 {
			return fmt.Errorf("privileged service ports require the sudo adapter")
		}
		if err := s.Ports.Check(ctx, port); err != nil {
			return fmt.Errorf("%w (change the configured service port)", err)
		}
	}
	if err := s.Files.Prepare(ctx, plan); err != nil {
		return err
	}
	started, err := s.Processes.Start(ctx, plan.Process)
	if err == nil {
		err = s.waitUntilReady(ctx, plan, id, started.PID)
	}
	if err == nil {
		return nil
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	if started.PID != 0 {
		err = errors.Join(err, s.Processes.Stop(cleanup, id, service.Stop))
	}
	if tail, tailErr := s.Files.LogTail(cleanup, id, 20); tailErr == nil && tail != "" {
		err = fmt.Errorf("%w\n%s", err, tail)
	}
	return err
}
