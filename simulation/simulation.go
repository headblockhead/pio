package simulation

import (
	"errors"
	"fmt"
	"slices"
)

type Ticker interface {
	Component

	Tick() error
}

type SimulationObserver interface {
	Nets() []*Net
	Tickers() []Ticker
}

type SimulationConfigurator interface {
	AddNet(*Net) error
	RemoveNet(*Net) error
	AddTicker(Ticker) error
	RemoveTicker(Ticker) error
}

type SimulationOperator interface {
	Tick() error

	TickCount() uint64
	ResetTickCount()
}

type Simulation struct {
	tickCount uint64
	nets      []*Net
	tickers   []Ticker
}

func New() *Simulation {
	return &Simulation{
		tickCount: 0,
		nets:      []*Net{},
		tickers:   []Ticker{},
	}
}

func (s *Simulation) Observer() SimulationObserver {
	return s
}

func (s *Simulation) Nets() []*Net      { return s.nets }
func (s *Simulation) Tickers() []Ticker { return s.tickers }

func (s *Simulation) Configurator() SimulationConfigurator {
	return s
}

var ErrSimulationNetAlreadyAdded = errors.New("already added")

func (s *Simulation) AddNet(net *Net) error {
	for _, n := range s.nets {
		if n.ID() == net.ID() {
			return fmt.Errorf("net [%v]: %w", net.Label(), ErrSimulationNetAlreadyAdded)
		}
	}
	s.nets = append(s.nets, net)
	return nil
}

var ErrSimulationNetNotCurrentlyAdded = errors.New("not currently added")

func (s *Simulation) RemoveNet(net *Net) error {
	for i, n := range s.nets {
		if n.ID() == net.ID() {
			s.nets = slices.Delete(s.nets, i, i+1)
			return nil
		}
	}
	return fmt.Errorf("net [%v]: %w", net.Label(), ErrSimulationNetNotCurrentlyAdded)
}

var ErrSimulationTickerAlreadyAdded = errors.New("already added")

func (s *Simulation) AddTicker(ticker Ticker) error {
	for _, t := range s.tickers {
		if t.ID() == ticker.ID() {
			return fmt.Errorf("ticker [%v]: %w", ticker.Label(), ErrSimulationTickerAlreadyAdded)
		}
	}
	s.tickers = append(s.tickers, ticker)
	return nil
}

var ErrSimulationTickerNotCurrentlyAdded = errors.New("not currently added")

func (s *Simulation) RemoveTicker(ticker Ticker) error {
	for i, t := range s.tickers {
		if t.ID() == ticker.ID() {
			s.tickers = slices.Delete(s.tickers, i, i+1)
			return nil
		}
	}
	return fmt.Errorf("ticker [%v]: %w", ticker.Label(), ErrSimulationTickerNotCurrentlyAdded)
}

func (s *Simulation) Operator() SimulationOperator {
	return s
}

func (s *Simulation) Tick() error {
	for _, net := range s.nets {
		if err := net.Solve(); err != nil {
			return fmt.Errorf("net [%v]: %w", net.Label(), err)
		}
	}
	for _, ticker := range s.tickers {
		if err := ticker.Tick(); err != nil {
			return fmt.Errorf("ticker [%v]: %w", ticker.Label(), err)
		}
	}
	for _, net := range s.nets {
		if err := net.Solve(); err != nil {
			return fmt.Errorf("net [%v]: %w", net.Label(), err)
		}
	}
	s.tickCount++
	return nil
}

func (s *Simulation) TickCount() uint64 { return s.tickCount }
func (s *Simulation) ResetTickCount()   { s.tickCount = 0 }
