package main

import (
	"fmt"
)

type ShippingStrategy interface {
	CalculateCost() string
}

type StandardShipping struct{}

func (s *StandardShipping) CalculateCost() string {
	return "$25.00"
}

type ExpressShipping struct{}

func (e *ExpressShipping) CalculateCost() string {
	return "$45.00"
}

type OvernightShipping struct{}

func (o *OvernightShipping) CalculateCost() string {
	return "$70.00"
}

type ShippingCalculator struct {
	strategy ShippingStrategy
}

func (c *ShippingCalculator) SetStrategy(s ShippingStrategy) {
	c.strategy = s
}

func (c *ShippingCalculator) Calculate() string {
	if c.strategy == nil {
		return "No shipping method selected."
	}
	return c.strategy.CalculateCost()
}

func main() {
	calculator := &ShippingCalculator{}

	fmt.Println("Select shipping method:")
	fmt.Println("1. Standard Shipping ($25.00)")
	fmt.Println("2. Express Shipping ($45.00)")
	fmt.Println("3. Overnight Shipping ($70.00)")

	var choice int
	fmt.Print("Enter your choice (1-3): ")
	fmt.Scanln(&choice)

	switch choice {
	case 1:
		calculator.SetStrategy(&StandardShipping{})
	case 2:
		calculator.SetStrategy(&ExpressShipping{})
	case 3:
		calculator.SetStrategy(&OvernightShipping{})
	default:
		fmt.Println("Invalid choice!")
		return
	}

	fmt.Printf("Shipping cost: %s\n", calculator.Calculate())
}
