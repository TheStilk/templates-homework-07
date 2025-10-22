package hotchocolate

import (
	"beverage/beverage"
	"bufio"
	"fmt"
	"os"
	"strings"
)

type HotChocolate struct{}

func New() beverage.Beverage {
	return &HotChocolate{}
}

func (h *HotChocolate) Brew() {
	fmt.Println("Mixing cocoa powder with hot water")
}

func (h *HotChocolate) AddCondiments() {
	fmt.Println("Adding marshmallows")
}

func (h *HotChocolate) CustomerWantsCondiments() (bool, error) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Would you like marshmallows? (y/n): ")
	input, err := reader.ReadString('\n')
	if err != nil {
		return false, err
	}
	input = strings.TrimSpace(strings.ToLower(input))
	switch input {
	case "y", "yes":
		return true, nil
	case "n", "no":
		return false, nil
	default:
		return false, fmt.Errorf("invalid input: %s", input)
	}
}
