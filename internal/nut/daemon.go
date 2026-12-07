package nut

import (
	"log/slog"
	"os"
	"os/exec"
)

type Manager struct {
	confPath string
	started  bool
	upsmon   *exec.Cmd
	logger   *slog.Logger
}

func NewManager(confPath string, logger *slog.Logger) *Manager {
	return &Manager{confPath: confPath, logger: logger}
}

func (m *Manager) Start() error {
	env := append(os.Environ(), "NUT_CONFPATH="+m.confPath)

	m.logger.Info("starting drivers")
	if err := m.run(env, "upsdrvctl", "-u", "root", "start"); err != nil {
		return err
	}

	m.logger.Info("starting upsd")
	if err := m.run(env, "upsd", "-u", "nut"); err != nil {
		return err
	}

	m.logger.Info("starting upsmon")
	cmd := exec.Command("upsmon", "-F")
	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}

	m.upsmon = cmd
	m.started = true
	return nil
}

func (m *Manager) Stop() {
	m.logger.Info("shutting down")

	if err := m.run(nil, "upsmon", "-c", "stop"); err != nil {
		m.logger.Warn("upsmon stop failed", "error", err)
	}
	if err := m.run(nil, "upsd", "-c", "stop"); err != nil {
		m.logger.Warn("upsd stop failed", "error", err)
	}
	if err := m.run(nil, "upsdrvctl", "stop"); err != nil {
		m.logger.Warn("upsdrvctl stop failed", "error", err)
	}

	m.logger.Info("shutdown complete")
}

func (m *Manager) Wait() error {
	if m.upsmon == nil {
		return nil
	}
	return m.upsmon.Wait()
}

func (m *Manager) Started() bool {
	return m.started
}

func (m *Manager) run(env []string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	if env != nil {
		cmd.Env = env
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
