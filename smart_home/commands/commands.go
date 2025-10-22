package commands

import (
	"errors"

	"smart_home/devices"
)

type ICommand interface {
	Execute()
	Undo()
}

type (
	LightOnCommand   struct{ light *devices.Light }
	LightOffCommand  struct{ light *devices.Light }
	DoorOpenCommand  struct{ door *devices.Door }
	DoorCloseCommand struct{ door *devices.Door }
	TVOnCommand      struct{ tv *devices.TV }
	TVOffCommand     struct{ tv *devices.TV }

	ThermostatIncreaseCommand struct {
		thermostat *devices.Thermostat
		prevTemp   int
	}
	ThermostatDecreaseCommand struct {
		thermostat *devices.Thermostat
		prevTemp   int
	}
	MultiUndoInvoker struct {
		history []ICommand
		size    int
	}
)

func NewLightOnCommand(l *devices.Light) *LightOnCommand {
	return &LightOnCommand{light: l}
}

func (c *LightOnCommand) Execute() {
	c.light.On()
}

func (c *LightOnCommand) Undo() {
	c.light.Off()
}

func NewLightOffCommand(l *devices.Light) *LightOffCommand {
	return &LightOffCommand{light: l}
}

func (c *LightOffCommand) Execute() {
	c.light.Off()
}

func (c *LightOffCommand) Undo() {
	c.light.On()
}

func NewDoorOpenCommand(d *devices.Door) *DoorOpenCommand {
	return &DoorOpenCommand{door: d}
}

func (c *DoorOpenCommand) Execute() {
	c.door.Open()
}

func (c *DoorOpenCommand) Undo() {
	c.door.Close()
}

func NewDoorCloseCommand(d *devices.Door) *DoorCloseCommand {
	return &DoorCloseCommand{door: d}
}

func (c *DoorCloseCommand) Execute() {
	c.door.Close()
}

func (c *DoorCloseCommand) Undo() {
	c.door.Open()
}

func NewThermostatIncreaseCommand(t *devices.Thermostat) *ThermostatIncreaseCommand {
	return &ThermostatIncreaseCommand{thermostat: t}
}

func (c *ThermostatIncreaseCommand) Execute() {
	c.prevTemp = c.thermostat.GetTemp()
	c.thermostat.Increase()
}

func (c *ThermostatIncreaseCommand) Undo() {
	for c.thermostat.GetTemp() > c.prevTemp {
		c.thermostat.Decrease()
	}
}

func NewThermostatDecreaseCommand(t *devices.Thermostat) *ThermostatDecreaseCommand {
	return &ThermostatDecreaseCommand{thermostat: t}
}

func (c *ThermostatDecreaseCommand) Execute() {
	c.prevTemp = c.thermostat.GetTemp()
	c.thermostat.Decrease()
}

func (c *ThermostatDecreaseCommand) Undo() {
	for c.thermostat.GetTemp() < c.prevTemp {
		c.thermostat.Increase()
	}
}

func NewTVOnCommand(t *devices.TV) *TVOnCommand {
	return &TVOnCommand{tv: t}
}

func (c *TVOnCommand) Execute() {
	c.tv.On()
}

func (c *TVOnCommand) Undo() {
	c.tv.Off()
}

func NewTVOffCommand(t *devices.TV) *TVOffCommand {
	return &TVOffCommand{tv: t}
}

func (c *TVOffCommand) Execute() {
	c.tv.Off()
}

func (c *TVOffCommand) Undo() {
	c.tv.On()
}

var ErrNoCommandsToUndo = errors.New("no commands to undo")

func NewMultiUndoInvoker(size int) *MultiUndoInvoker {
	return &MultiUndoInvoker{
		history: make([]ICommand, 0, size),
		size:    size,
	}
}

func (i *MultiUndoInvoker) ExecuteCommand(cmd ICommand) {
	cmd.Execute()
	if len(i.history) >= i.size {
		i.history = i.history[1:]
	}
	i.history = append(i.history, cmd)
}

func (i *MultiUndoInvoker) UndoLast() error {
	if len(i.history) == 0 {
		return ErrNoCommandsToUndo
	}
	last := i.history[len(i.history)-1]
	i.history = i.history[:len(i.history)-1]
	last.Undo()
	return nil
}
