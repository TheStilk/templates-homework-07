package coffee

import (
	"beverage/beverage"
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Coffee struct{}

func New() beverage.Beverage {
	return &Coffee{}
}

func (c *Coffee) Brew() {
	fmt.Println("Dripping coffee through filter")
}

func (c *Coffee) AddCondiments() {
	fmt.Println("Adding sugar and milk")
}

func (c *Coffee) CustomerWantsCondiments() (bool, error) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Would you like milk and sugar? (y/n): ")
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
