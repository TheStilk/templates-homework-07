package invoker

import "smart_home/commands"

type Invoker struct {
	cmd commands.ICommand
}

func NewInvoker(cmd commands.ICommand) *Invoker {
	return &Invoker{cmd: cmd}
}

func (i *Invoker) Execute() {
	i.cmd.Execute()
}

func (i *Invoker) Undo() {
	i.cmd.Undo()
}
