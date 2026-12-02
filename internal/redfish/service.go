// SPDX-FileCopyrightText: (C) 2019 Grendel Authors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package redfish

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/stmcginnis/gofish/oem/dell"
	"github.com/stmcginnis/gofish/schemas"
	"github.com/ubccr/grendel/internal/settings"
	"github.com/ubccr/grendel/pkg/model"
)

type Service struct {
	// source gives the config to use for one operation, which for a service built from the settings follows them as they change
	source     func() conf
	registries registryCache
}

type conf struct {
	cfg  Config
	opts Options
}

func New(cfg Config) *Service {
	c := conf{cfg: cfg, opts: cfg.options()}
	return &Service{source: func() conf { return c }}
}

func NewFromSettings() *Service {
	live := settings.Derive(func() conf {
		cfg := ConfigFromSettings()
		return conf{cfg: cfg, opts: cfg.options()}
	})
	return &Service{source: live.Get}
}

type PowerRequest struct {
	Target PowerTarget
	// Reset is ignored when Target is TargetBMC, which is always a graceful restart
	Reset schemas.ResetType
	Boot  schemas.BootSource
}

type PowerTarget string

const (
	TargetHost PowerTarget = "host"
	TargetBMC  PowerTarget = "bmc"
)

type IndicatorRequest struct {
	On bool
}

type ClearJobsRequest struct {
	All bool
	IDs []string
}

type JobList struct {
	Jobs []*schemas.Job
}

type SELRequest struct {
	Limit int
}

type SELLog struct {
	Entries []*schemas.LogEntry
}

// ImportConfigRequest is one import for every target. Body is sent as is apart from ShareParameters.ShareName, which is per node and taken from ShareNames by target name
type ImportConfigRequest struct {
	Body dell.ImportSystemConfigurationBody
	// PortNumber is the share's port, sent only when set. Leave it empty for the scheme's default port, since only iDRAC9 7.00.00 and later accept it
	PortNumber string
	ShareNames map[string]string
}

type InstallFirmwareRequest struct {
	Body dell.InstallFromRepoBody
	// ClearJobs empties the job queue first. Only applies when Body.ApplyUpdate is true
	ClearJobs bool
}

type FirmwareUpdates struct {
	Updates dell.UpdateList
}

func (s *Service) Status(ctx context.Context, targets []Target) []NodeResult[model.RedfishSystem] {
	return run(ctx, s, targets, s.statusOne)
}

func (s *Service) NICs(ctx context.Context, targets []Target) []NodeResult[model.BmcNICList] {
	return run(ctx, s, targets, s.nicsOne)
}

// Power changes the power state of every target, or of their BMCs
func (s *Service) Power(ctx context.Context, targets []Target, req PowerRequest) []NodeResult[Ack] {
	return run(ctx, s, targets, func(ctx context.Context, t Target) (*Ack, error) { return s.powerOne(ctx, t, req) })
}

func (s *Service) Indicator(ctx context.Context, targets []Target, req IndicatorRequest) []NodeResult[Ack] {
	return run(ctx, s, targets, func(ctx context.Context, t Target) (*Ack, error) { return s.indicatorOne(ctx, t, req) })
}

func (s *Service) Jobs(ctx context.Context, targets []Target) []NodeResult[JobList] {
	return run(ctx, s, targets, s.jobsOne)
}

func (s *Service) ClearJobs(ctx context.Context, targets []Target, req ClearJobsRequest) []NodeResult[Ack] {
	return run(ctx, s, targets, func(ctx context.Context, t Target) (*Ack, error) { return s.clearJobsOne(ctx, t, req) })
}

func (s *Service) SEL(ctx context.Context, targets []Target, req SELRequest) []NodeResult[SELLog] {
	return run(ctx, s, targets, func(ctx context.Context, t Target) (*SELLog, error) { return s.selOne(ctx, t, req) })
}

func (s *Service) ClearSEL(ctx context.Context, targets []Target) []NodeResult[Ack] {
	return run(ctx, s, targets, s.clearSELOne)
}

// AutoConfigure sets every target's iDRAC to auto configure once, which renews its DHCP lease and requests a config file from Grendel
func (s *Service) AutoConfigure(ctx context.Context, targets []Target) []NodeResult[Ack] {
	return run(ctx, s, targets, s.autoConfigureOne)
}

func (s *Service) ImportConfig(ctx context.Context, targets []Target, req ImportConfigRequest) []NodeResult[Ack] {
	return run(ctx, s, targets, func(ctx context.Context, t Target) (*Ack, error) { return s.importConfigOne(ctx, t, req) })
}

// FirmwareUpdates lists the updates every target's iDRAC found in its last catalog comparison
func (s *Service) FirmwareUpdates(ctx context.Context, targets []Target) []NodeResult[FirmwareUpdates] {
	return run(ctx, s, targets, s.firmwareUpdatesOne)
}

// InstallFirmware compares every target's firmware against a catalog, and queues the updates when asked to
func (s *Service) InstallFirmware(ctx context.Context, targets []Target, req InstallFirmwareRequest) []NodeResult[Ack] {
	return run(ctx, s, targets, func(ctx context.Context, t Target) (*Ack, error) { return s.installFirmwareOne(ctx, t, req) })
}

// run applies bmc.run_timeout, so a large nodeset of wedged BMCs still produces a response in bounded time
func run[T any](ctx context.Context, s *Service, targets []Target, fn func(context.Context, Target) (*T, error)) []NodeResult[T] {
	if s.source().cfg.RunTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.source().cfg.RunTimeout)
		defer cancel()
	}

	return Run(ctx, targets, s.source().opts, fn)
}

// done is the payload for operations that report nothing but their outcome
func done() (*Ack, error) { return &Ack{}, nil }

// doneWith reports success along with a note about what was actually done
func doneWith(format string, args ...any) (*Ack, error) {
	return &Ack{Note: fmt.Sprintf(format, args...)}, nil
}

// clearEach attempts every item even after one refuses, but stops once ctx ends, since every request after that fails without reaching the BMC
func clearEach(ctx context.Context, noun string, names []string, clear func(i int) error) (*Ack, error) {
	var (
		failed   []string
		firstErr error
		cleared  int
	)

	for i, name := range names {
		if ctx.Err() != nil {
			break
		}
		if err := clear(i); err != nil {
			// the deadline cut this request off, so it counts with the ones left rather than as a refusal
			if ctx.Err() != nil {
				break
			}
			log.Debugf("failed to clear %s %s: %s", noun, name, err)
			failed = append(failed, name)
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		cleared++
	}

	left := len(names) - cleared - len(failed)
	if firstErr == nil && left == 0 {
		return doneWith("cleared %d %s", len(names), noun)
	}

	msg := fmt.Sprintf("cleared %d of %d %s", cleared, len(names), noun)
	if firstErr != nil {
		msg += fmt.Sprintf(", failed on %s: %s", strings.Join(failed, ", "), errorMessage(firstErr))
	}
	if left > 0 {
		msg += fmt.Sprintf(", stopped with %d left: %s", left, errorMessage(ctx.Err()))
	}
	return nil, errors.New(msg)
}
