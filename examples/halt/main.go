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

// This example stops one motor, then the whole toy, then every toy.
func main() {
	if err := halt(); err != nil {
		log.Fatal(err)
	}
}

func halt() error {
	if len(os.Args) != 2 {
		return errors.New(`usage: halt "Lovense Dolce"`)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	session, err := intiface.Dial(ctx, "ws://localhost:12345", "halt example")
	if err != nil {
		return err
	}
	defer session.Close()

	found, err := session.Await(ctx, os.Args[1])
	if err != nil {
		return err
	}

	if err := found.Drive(ctx, toy.Vibration, 0.3); err != nil {
		return err
	}
	time.Sleep(2 * time.Second)

	fmt.Println("Halt the first motor, the others keep going")
	if err := found.Motors[0].Halt(ctx); err != nil {
		return err
	}
	time.Sleep(2 * time.Second)

	fmt.Println("Halt the toy's movement, its live sensors keep going")
	if err := found.Halt(ctx, toy.Movement); err != nil {
		return err
	}
	time.Sleep(2 * time.Second)

	fmt.Println("Halt everything on every toy")

	return session.Halt(ctx)
}
