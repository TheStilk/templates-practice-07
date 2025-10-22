package device

import "fmt"

type (
	Light          struct{}
	Television     struct{}
	AirConditioner struct{}
)

func (l *Light) On()  { fmt.Println("Light is on") }
func (l *Light) Off() { fmt.Println("Light is off") }

func (t *Television) On()  { fmt.Println("Television is on") }
func (t *Television) Off() { fmt.Println("Television is off") }

func (a *AirConditioner) On()  { fmt.Println("AirConditioner is on") }
func (a *AirConditioner) Off() { fmt.Println("AirConditioner is off") }
