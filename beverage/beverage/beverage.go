package beverage

import (
	"fmt"
)

type Beverage interface {
	Brew()
	AddCondiments()
	CustomerWantsCondiments() (bool, error)
}

func Prepare(b Beverage) {
	fmt.Println("Boiling water")
	b.Brew()
	fmt.Println("Pouring into cup")
	wants, err := b.CustomerWantsCondiments()
	if err != nil {
		fmt.Println("Error reading input:", err)
		return
	}
	if wants {
		b.AddCondiments()
	}
}
