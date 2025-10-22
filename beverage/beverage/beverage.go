package beverage

import "fmt"

type Beverage interface {
	BoilWater()
	Brew()
	AddCondiments()
	Chill()
}

func PrepareBeverage(b Beverage) {
	b.BoilWater()
	b.Brew()
	b.AddCondiments()
	b.Chill()
}

func DefaultBoilWater() {
	fmt.Println("Water in boiled")
}

func DefaultChill() {
	fmt.Println("Baverage in chilled")
}

type (
	Tea          struct{}
	Coffee       struct{}
	HotChocolate struct{}
)

func (t *Tea) BoilWater()     { DefaultBoilWater() }
func (t *Tea) Brew()          { fmt.Print("Adding tea") }
func (t *Tea) AddCondiments() { fmt.Println("Adding lemon") }
func (t *Tea) Chill()         { DefaultChill() }

func (c *Coffee) BoilWater()     { DefaultBoilWater() }
func (c *Coffee) Brew()          { fmt.Print("Adding coffee") }
func (c *Coffee) AddCondiments() { fmt.Println("Adding sugar and milk") }
func (c *Coffee) Chill()         { DefaultChill() }

func (hc *HotChocolate) BoilWater()     { DefaultBoilWater() }
func (hc *HotChocolate) Brew()          { fmt.Print("Adding hot chocolate") }
func (hc *HotChocolate) AddCondiments() { fmt.Println("Adding marshmellow") }
func (hc *HotChocolate) Chill()         { DefaultChill() }
