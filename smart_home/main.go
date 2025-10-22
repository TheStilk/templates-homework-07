package main

import (
	"fmt"

	"smart_home/commands"
	"smart_home/devices"
)

func main() {
	invoker := commands.NewMultiUndoInvoker(5)

	light := devices.NewLight()
	door := devices.NewDoor()
	thermo := devices.NewThermostat()
	tv := devices.NewTV()

	invoker.ExecuteCommand(commands.NewLightOnCommand(light))
	invoker.ExecuteCommand(commands.NewDoorOpenCommand(door))
	invoker.ExecuteCommand(commands.NewThermostatIncreaseCommand(thermo))
	invoker.ExecuteCommand(commands.NewTVOnCommand(tv))

	fmt.Println("\n--- Undoing last 2 commands ---")
	invoker.UndoLast()
	invoker.UndoLast()

	fmt.Println("\n--- Undo until empty ---")
	for {
		err := invoker.UndoLast()
		if err != nil {
			fmt.Println("Undo finished:", err)
			break
		}
	}
}
