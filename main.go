package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"sync"
	"time"
)

func generateBays(n int) []string {
	var bays []string

	for i := 0; i < n; i++ {
		bays = append(bays, "Bay "+strconv.Itoa(i))
	}

	return bays
}

func processVehicle(v Vehicle, bay string) error {
	// fmt.Printf("Processing vehicle: %+v\n", v)
	r := rand.Float64() * 10
	err := v.load(r, bay)
	if err != nil {
		return err
	}
	return nil
}

func processFleet(vehicles []Vehicle, num_bay int) {
	var wg sync.WaitGroup
	bays := make(chan string, num_bay)
	for _, b := range generateBays(num_bay) {
		bays <- b
		// defer close(bays)
	}

	fmt.Printf("=====================> Processing fleets using %d bay(s).... <=====================\n\n", num_bay)

	for _, v := range vehicles {
		wg.Add(1)

		go func(v Vehicle) {
			bay := <-bays
			defer wg.Done()
			defer func() { bays <- bay }()
			fmt.Printf("Docking %v @ %s =====================>\n", v, bay)
			err := processVehicle(v, bay)
			if err != nil {
				// log.Fatal(err)
				// os.Exit(1)
				fmt.Printf("Error @ %v: %v\n", v, err)
			}
			// fmt.Printf("Processing %+v\n", v)
			fmt.Printf("Completed %v @ %s=====================>\n\n", v, bay)

		}(v)
		// defer close(bays)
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

	processFleet(vehicles, 3)

}
