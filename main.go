package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"sync"
	"time"
)

type Bay struct {
	id string
}

func processVehicle(v Vehicle) error {
	// fmt.Printf("Processing vehicle: %+v\n", v)
	r := rand.Float64() * 10
	err := v.load(r)
	if err != nil {
		return err
	}
	return nil
}

func processFleet(vehicles []Vehicle, num_bay int) {
	var wg sync.WaitGroup
	bays := make(chan struct{}, num_bay)

	fmt.Printf("Processing fleets using %d bay(s)....\n", num_bay)

	for _, v := range vehicles {
		wg.Add(1) // number of concurrent processes to run
		bays <- struct{}{}

		go func(v Vehicle) {
			defer wg.Done()
			defer func() { <-bays }()

			err := processVehicle(v)
			if err != nil {
				log.Fatal(err)
				os.Exit(1)
			}
			// fmt.Printf("Processing %+v\n", v)

		}(v)
	}

	wg.Wait()

}

func main() {

	rand.Seed(time.Now().UnixNano())
	// Create a simulation of a truck loading bay to practice concurrency and goroutine
	vehicles := []Vehicle{
		&Truck{id: "Truck-1", content: 0.0, capacity: 9.5},
		&Truck{id: "Truck-2", content: 0.0, capacity: 9.5},
		&Truck{id: "Truck-3", content: 0.0, capacity: 9.5},
		&Truck{id: "Truck-4", content: 0.0, capacity: 9.5},
		&Truck{id: "Truck-5", capacity: 5.5},
		&Car{id: "Car-1", content: 0.0, capacity: 0.5},
		&Car{id: "Car-2", content: 0.0, capacity: 1.5},
		&Truck{id: "Truck-6", capacity: 9.5},
		&Car{id: "Car-3", capacity: 2.5},
		&Truck{id: "Truck-7", capacity: 7.5},
		&Car{id: "Car-4", capacity: 1.5},
	}

	processFleet(vehicles, 5)
	// c1 := &Car("carr", 0.0, 2.0)
	// c1.load(3.5)
	// fmt.Printf("car: %+v", c1)

}
