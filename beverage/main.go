package main

import "beverage/beverage"

func main() {
	tea := &beverage.Tea{}
	coffee := &beverage.Coffee{}
	hotchocolate := &beverage.HotChocolate{}

	beverage.PrepareBeverage(tea)
	beverage.PrepareBeverage(coffee)
	beverage.PrepareBeverage(hotchocolate)
}
