package moduler

import (
	"context"
	"sync"
)

type Module interface {
	Start(ctx context.Context)
	Stop(ctx context.Context)
}

type Moduler struct {
	modules []Module
}

func New(modules ...Module) *Moduler {
	return &Moduler{
		modules: modules,
	}
}

func (m *Moduler) Start(ctx context.Context) {
	for _, module := range m.modules {
		module.Start(ctx)
	}
}

func (m *Moduler) Stop(ctx context.Context) {
	wait := &sync.WaitGroup{}

	for _, m := range m.modules {
		wait.Go(func() { m.Stop(ctx) })
	}

	wait.Wait()
}
