package command

import (
	"smart_home/device"
)

type Command interface {
	Execute()
	Undo()
}

type (
	LightOnCommand           struct{ light *device.Light }
	LightOffCommand          struct{ light *device.Light }
	TelevisionOnCommand      struct{ tv *device.Television }
	TelevisionOffCommand     struct{ tv *device.Television }
	AirConditionerOnCommand  struct{ ac *device.AirConditioner }
	AirConditionerOffCommand struct{ ac *device.AirConditioner }
)

func NewLightOnCommand(light *device.Light) *LightOnCommand   { return &LightOnCommand{light: light} }
func NewLightOffCommand(light *device.Light) *LightOffCommand { return &LightOffCommand{light: light} }
func (c *LightOnCommand) Execute()                            { c.light.On() }
func (c *LightOnCommand) Undo()                               { c.light.Off() }
func (c *LightOffCommand) Execute()                           { c.light.Off() }
func (c *LightOffCommand) Undo()                              { c.light.On() }

func NewTelevisionOnCommand(tv *device.Television) *TelevisionOnCommand {
	return &TelevisionOnCommand{tv: tv}
}

func NewTelevisionOffCommand(tv *device.Television) *TelevisionOffCommand {
	return &TelevisionOffCommand{tv: tv}
}
func (c *TelevisionOnCommand) Execute()  { c.tv.On() }
func (c *TelevisionOnCommand) Undo()     { c.tv.Off() }
func (c *TelevisionOffCommand) Execute() { c.tv.Off() }
func (c *TelevisionOffCommand) Undo()    { c.tv.On() }

func NewAirConditionerOnCommand(ac *device.AirConditioner) *AirConditionerOnCommand {
	return &AirConditionerOnCommand{ac: ac}
}

func NewAirConditionerOffCommand(ac *device.AirConditioner) *AirConditionerOffCommand {
	return &AirConditionerOffCommand{ac: ac}
}
func (c *AirConditionerOnCommand) Execute()  { c.ac.On() }
func (c *AirConditionerOnCommand) Undo()     { c.ac.Off() }
func (c *AirConditionerOffCommand) Execute() { c.ac.Off() }
func (c *AirConditionerOffCommand) Undo()    { c.ac.On() }
