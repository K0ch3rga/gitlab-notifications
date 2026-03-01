package usecase

import (
	"context"
	"errors"
	"fmt"
)

type ServerManagerInterface interface {
	Init() error
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Status() (bool, error)
}

type ServerUseCase struct {
	manager ServerManagerInterface
}

func NewServer(manager ServerManagerInterface) *ServerUseCase {
	return &ServerUseCase{manager: manager}
}

func (sm *ServerUseCase) StartServer(ctx context.Context) error {
	if status, err := sm.manager.Status(); err == nil && status {
		return errors.New("server is already running")
	}

	if err := sm.manager.Init(); err != nil {
		return fmt.Errorf("failed to initialize server: %w", err)
	}

	if err := sm.manager.Start(ctx); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

func (sm *ServerUseCase) StopServer(ctx context.Context) error {
	status, err := sm.manager.Status()
	if err != nil {
		return fmt.Errorf("failed to check server status: %w", err)
	}

	if !status {
		return errors.New("server is not running")
	}

	if err := sm.manager.Stop(ctx); err != nil {
		return fmt.Errorf("failed to stop server: %w", err)
	}

	return nil
}
