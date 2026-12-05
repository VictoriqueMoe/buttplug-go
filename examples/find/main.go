package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/VictoriqueMoe/buttplug-go/intiface"
	"github.com/VictoriqueMoe/buttplug-go/toy"
)

// This example finds toys and prints what each one can do.
func main() {
	if err := find(); err != nil {
		log.Fatal(err)
	}
}

func find() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	session, err := intiface.Dial(ctx, "ws://localhost:12345", "find example")
	if err != nil {
		return err
	}
	defer session.Close()

	fmt.Println("Connected to", session.Server)
	fmt.Println("Looking for toys, press Ctrl+C to stop")

	for found, err := range session.Discover(ctx) {
		if err != nil {
			return err
		}

		describe(found)

		go func() {
			<-found.Gone
			fmt.Println(found.Model, "disconnected")
		}()
	}

	return nil
}

func describe(found *toy.Toy) {
	fmt.Printf("\n%s (nickname %q, slot %d)\n", found.Model, found.Nickname(), found.Slot)

	for _, motor := range found.Motors {
		fmt.Printf("  motor: %s, steps %d to %d, %q\n", motor.Motion, motor.Lowest, motor.Highest, motor.Label)
	}

	for _, axis := range found.Axes {
		fmt.Printf("  axis: steps %d to %d, moves take %v to %v, %q\n", axis.Lowest, axis.Highest, axis.Fastest, axis.Slowest, axis.Label)
	}

	for _, sensor := range found.Sensors {
		fmt.Printf("  sensor: %s, readable %v, live %v, %q\n", sensor.Sense, sensor.Readable, sensor.Live, sensor.Label)
	}

	for _, name := range found.Unsupported {
		fmt.Println("  not supported by this library yet:", name)
	}
}
