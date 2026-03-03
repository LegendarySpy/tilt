package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func RunSensorMode() error {
	fmt.Println("Sensor monitor mode")
	fmt.Println("Press Ctrl+C to stop.")

	samples, sensorErr := StartSensor()
	defer StopSensor()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	var latest RawAccel
	var haveSample bool

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	for {
		select {
		case <-sig:
			fmt.Println("\nStopped.")
			return nil
		case err, ok := <-sensorErr:
			if ok && err != nil {
				return err
			}
			sensorErr = nil
		case s := <-samples:
			latest = s
			haveSample = true
		case <-ticker.C:
			if haveSample {
				fmt.Printf("\rX: %+0.4f   Y: %+0.4f   Z: %+0.4f", latest.X, latest.Y, latest.Z)
			}
		}
	}
}
