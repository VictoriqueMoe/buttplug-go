package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"

	"github.com/VictoriqueMoe/buttplug-go/intiface"
	"github.com/VictoriqueMoe/buttplug-go/toy"
)

// This example reads a toy's sensors, then prints live readings until you press Ctrl+C.
func main() {
	if err := sensors(); err != nil {
		log.Fatal(err)
	}
}

func sensors() error {
	if len(os.Args) != 2 {
		return errors.New(`usage: sensor "Lovense Lush"`)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	session, err := intiface.Dial(ctx, "ws://localhost:12345", "sensor example")
	if err != nil {
		return err
	}
	defer session.Close()

	found, err := session.Await(ctx, os.Args[1])
	if err != nil {
		return err
	}

	var watching sync.WaitGroup
	for _, sensor := range found.Sensors {
		if sensor.Readable {
			value, err := sensor.Read(ctx)
			if err != nil {
				return err
			}
			fmt.Printf("Read: %s is %d\n", sensor.Sense, value)
		}

		if sensor.Live {
			fmt.Printf("Watch: %s, press Ctrl+C to stop\n", sensor.Sense)
			watching.Go(func() {
				watch(ctx, sensor)
			})
		}
	}
	watching.Wait()

	return nil
}

func watch(ctx context.Context, sensor *toy.Sensor) {
	for value, err := range sensor.Watch(ctx) {
		if err != nil {
			log.Println(err)
			return
		}

		fmt.Printf("%s: %d\n", sensor.Sense, value)
	}
}
