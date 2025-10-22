package remote

import "smart_home/command"

type RemoteControl struct {
	onCommand  command.Command
	offCommand command.Command
}

func (r *RemoteControl) SetCommands(onCmd, offCmd command.Command) {
	r.onCommand = onCmd
	r.offCommand = offCmd
}

func (r *RemoteControl) PressOnButton() {
	r.onCommand.Execute()
}

func (r *RemoteControl) PressOffButton() {
	r.offCommand.Execute()
}

func (r *RemoteControl) PressUndoButton() {
	r.onCommand.Undo()
}
