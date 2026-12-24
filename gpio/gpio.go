package gpio

import (
	"errors"
	"fmt"
)

type Function uint

const (
	FunctionNone Function = iota
	FunctionPIO0
	FunctionPIO1
)

type Observer interface {
	OutputEnableOverride() Override
	OutputOverride() Override
	InputOverride() Override
	Function() Function
}

type Configurator interface {
	SetOutputEnableOverride(Override) error
	SetOutputOverride(Override) error
	SetInputOverride(Override) error
	SetFunction(Function) error
}

type Operator interface {
	Observer
}

type GPIO struct {
	outputEnableOverride Override
	outputOverride       Override
	inputOverride        Override
	function             Function
}

func New() *GPIO {
	return &GPIO{
		outputEnableOverride: OverrideNone,
		outputOverride:       OverrideNone,
		inputOverride:        OverrideNone,
		function:             FunctionNone,
	}
}

func (g *GPIO) Observer() Observer {
	return g
}

func (g *GPIO) OutputEnableOverride() Override { return g.outputEnableOverride }
func (g *GPIO) OutputOverride() Override       { return g.outputOverride }
func (g *GPIO) InputOverride() Override        { return g.inputOverride }
func (g *GPIO) Function() Function             { return g.function }

func (g *GPIO) Configurator() Configurator {
	return g
}

func (g *GPIO) Operator() Operator {
	return g
}

var ErrOverrideInvalid = errors.New("override invalid")

func SetOverrideValue(o *Override, v Override) error {
	if (v != OverrideNone) && (v != OverrideInvert) && (v != OverrideAlways0) && (v != OverrideAlways1) {
		return fmt.Errorf("%w: %d", ErrOverrideInvalid, v)
	}
	*o = v
	return nil
}

func (g *GPIO) SetOutputEnableOverride(o Override) error {
	return SetOverrideValue(&g.outputEnableOverride, o)
}
func (g *GPIO) SetOutputOverride(o Override) error {
	return SetOverrideValue(&g.outputOverride, o)
}
func (g *GPIO) SetInputOverride(o Override) error {
	return SetOverrideValue(&g.inputOverride, o)
}

var ErrFunctionInvalid = errors.New("function invalid")

func (g *GPIO) SetFunction(f Function) error {
	if (f != FunctionNone) && (f != FunctionPIO0) && (f != FunctionPIO1) {
		return fmt.Errorf("%w: %d", ErrFunctionInvalid, f)
	}
	g.function = f
	return nil
}
