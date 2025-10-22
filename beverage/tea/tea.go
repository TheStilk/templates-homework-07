package tea

import (
	"beverage/beverage"
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Tea struct{}

func New() beverage.Beverage {
	return &Tea{}
}

func (t *Tea) Brew() {
	fmt.Println("Steeping the tea")
}

func (t *Tea) AddCondiments() {
	fmt.Println("Adding lemon")
}

func (t *Tea) CustomerWantsCondiments() (bool, error) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Would you like lemon? (y/n): ")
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
