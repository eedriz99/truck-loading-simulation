package main

import (
	"errors"
	"fmt"
	"math"
)

type Vehicle interface {
	load(quantity float64, bay string) error
	unload(quantity float64, bay string) error
}

type Truck struct {
	id       string
	content  float64
	capacity float64
}

// func NewTruck(id string, capacity float64) *Truck {
// 	return &Truck{
// 		id: id
// 		content:  0.0,
// 		capacity: capacity,
// 	}
// }

func (t *Truck) load(quantity float64, bay string) error {
	fmt.Printf("Processing %s with load %.1f Tons @ %s.\n", t.id, quantity, bay)
	diff := t.capacity - t.content
	if diff <= 0 {
		return errors.New("Truck load capacity reached!!!")
	}

	tp := math.Min(diff, quantity)
	t.content += tp
	fmt.Printf("%s ready with %.1f/%.1f Tons\n", t.id, t.content, t.capacity)
	return nil
}

func (t *Truck) unload(quantity float64, bay string) error {
	if t.content <= 0 {
		return errors.New("vehicle enpty - nothing to unload!!!")
	}
	t.content -= quantity
	return nil
}

type Car struct {
	id       string
	content  float64
	capacity float64
}

// func NewCar(id string, capacity float64) *Car {
// 	return &Car{
// 		id:       id,
// 		content:  0.0,
// 		capacity: capacity,
// 	}
// }

func (c *Car) load(quantity float64, bay string) error {
	fmt.Printf("Processing %s with load %.1f Tons @ %s.\n", c.id, quantity, bay)
	diff := c.capacity - c.content
	if diff <= 0 {
		return errors.New("Car load capacity reached!!!")
	}

	tp := math.Min(diff, quantity)
	c.content += tp
	fmt.Printf("%s ready with %.1f/%.1f Tons\n", c.id, c.content, c.capacity)
	return nil

}

func (c *Car) unload(quantity float64, bay string) error {
	if c.content <= 0 {
		return errors.New("vehicle empty - nothing to unload!!!")
	}
	c.content -= quantity
	return nil
}
