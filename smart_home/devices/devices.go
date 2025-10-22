package devices

import "fmt"

type (
	Light      struct{ on bool }
	Door       struct{ open bool }
	Thermostat struct{ temp int }
	TV         struct{ on bool }
)

func NewLight() *Light           { return &Light{} }
func NewDoor() *Door             { return &Door{} }
func NewThermostat() *Thermostat { return &Thermostat{temp: 20} }
func NewTV() *TV                 { return &TV{} }

func (l *Light) On() {
	l.on = true
	fmt.Println("Light is ON")
}

func (l *Light) Off() {
	l.on = false
	fmt.Println("Light is OFF")
}

func (l *Light) IsOn() bool {
	return l.on
}

func (d *Door) Open() {
	d.open = true
	fmt.Println("Door is OPEN")
}

func (d *Door) Close() {
	d.open = false
	fmt.Println("Door is CLOSED")
}

func (d *Door) IsOpen() bool {
	return d.open
}

func (t *Thermostat) Increase() {
	t.temp++
	fmt.Printf("Thermostat increased to %d°C\n", t.temp)
}

func (t *Thermostat) Decrease() {
	t.temp--
	fmt.Printf("Thermostat decreased to %d°C\n", t.temp)
}

func (t *Thermostat) GetTemp() int {
	return t.temp
}

func (t *TV) On() {
	t.on = true
	fmt.Println("TV is ON")
}

func (t *TV) Off() {
	t.on = false
	fmt.Println("TV is OFF")
}

func (t *TV) IsOn() bool {
	return t.on
}
