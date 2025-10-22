package main

import (
	"fmt"
	"smart_home/command"
	"smart_home/device"
	"smart_home/remote"
)

func main() {
	light := &device.Light{}
	tv := &device.Television{}
	ac := &device.AirConditioner{}

	lightOn := command.NewLightOnCommand(light)
	lightOff := command.NewLightOffCommand(light)

	tvOn := command.NewTelevisionOnCommand(tv)
	tvOff := command.NewTelevisionOffCommand(tv)

	acOn := command.NewAirConditionerOnCommand(ac)
	acOff := command.NewAirConditionerOffCommand(ac)

	remoteControl := &remote.RemoteControl{}

	setAndRun := func(onCmd, offCmd command.Command, name string) {
		fmt.Printf("\nControl %s:\n", name)
		remoteControl.SetCommands(onCmd, offCmd)
		remoteControl.PressOnButton()
		remoteControl.PressOffButton()
		remoteControl.PressUndoButton()
	}

	setAndRun(lightOn, lightOff, "light")
	setAndRun(tvOn, tvOff, "television")
	setAndRun(acOn, acOff, "airconditioner")
}
