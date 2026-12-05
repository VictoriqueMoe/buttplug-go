package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/VictoriqueMoe/buttplug-go/intiface"
)

// This example moves a stroker up and down, then to the middle.
func main() {
	if err := stroke(); err != nil {
		log.Fatal(err)
	}
}

func stroke() error {
	if len(os.Args) != 2 {
		return errors.New(`usage: stroker "Lovense Solace Pro"`)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	session, err := intiface.Dial(ctx, "ws://localhost:12345", "stroker example")
	if err != nil {
		return err
	}
	defer session.Close()

	found, err := session.Await(ctx, os.Args[1])
	if err != nil {
		return err
	}

	if len(found.Axes) == 0 {
		return fmt.Errorf("%s has no timed moves", found.Model)
	}
	axis := found.Axes[0]

	fmt.Println("Glide: up and down slowly, three times")
	for range 3 {
		for _, position := range []float64{0.8, 0.2} {
			if err := axis.Glide(ctx, position, 2*time.Second); err != nil {
				return err
			}
			time.Sleep(2 * time.Second)
		}
	}

	fmt.Println("Step: to the middle, using the toy's own steps")
	middle := axis.Lowest + (axis.Highest-axis.Lowest)/2
	if err := axis.Step(ctx, middle, 2*time.Second); err != nil {
		return err
	}
	time.Sleep(2 * time.Second)

	return found.Halt(ctx)
}
