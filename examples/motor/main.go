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
	"github.com/VictoriqueMoe/buttplug-go/toy"
)

// This example vibrates a toy, turns each motor up step by step, then stops it.
func main() {
	if err := motors(); err != nil {
		log.Fatal(err)
	}
}

func motors() error {
	if len(os.Args) != 2 {
		return errors.New(`usage: motor "Lovense Lush"`)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	session, err := intiface.Dial(ctx, "ws://localhost:12345", "motor example")
	if err != nil {
		return err
	}
	defer session.Close()

	found, err := session.Await(ctx, os.Args[1])
	if err != nil {
		return err
	}

	fmt.Println("Drive: every vibrator at 30%")
	if err := found.Drive(ctx, toy.Vibration, 0.3); err != nil {
		return err
	}
	time.Sleep(2 * time.Second)

	for i, motor := range found.Motors {
		if motor.Motion != toy.Vibration {
			continue
		}

		fmt.Printf("Step: vibrator %d, one step at a time up to half power\n", i+1)
		for step := range motor.Highest / 2 {
			if err := motor.Step(ctx, step+1); err != nil {
				return err
			}
			time.Sleep(300 * time.Millisecond)
		}

		fmt.Printf("Halt: vibrator %d\n", i+1)
		if err := motor.Halt(ctx); err != nil {
			return err
		}
		time.Sleep(time.Second)
	}

	return nil
}
