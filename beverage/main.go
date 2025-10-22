package main

import (
	"beverage/beverage"
	"beverage/coffee"
	"beverage/hotchocolate"
	"beverage/tea"
)

func main() {
	beverage.Prepare(tea.New())
	println()
	beverage.Prepare(coffee.New())
	println()
	beverage.Prepare(hotchocolate.New())
}
