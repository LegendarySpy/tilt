package main

import (
	"fmt"
	"math"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mousephysics/physics"
)

func RunMouseMode() error {
	fmt.Println("Mouse tilt mode")
	fmt.Println("Hold your laptop still for calibration...")

	samples, sensorErr := StartSensor()
	defer StopSensor()

	neutral, err := calibrateNeutral(samples, sensorErr, 50, 3*time.Second)
	if err != nil {
		return err
	}

	cfg := physics.DefaultMouseConfig
	state := &physics.State{}
	minX, minY, maxX, maxY := MainDisplayBounds()
	mouseX, mouseY := GetMousePosition()

	tickHz := 120.0
	ticker := time.NewTicker(time.Duration(float64(time.Second) / tickHz))
	defer ticker.Stop()
	lastStep := time.Now()

	var latest RawAccel
	var haveSample bool

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	fmt.Println("Tilt the laptop. Ctrl+C to stop.")

	for {
		select {
		case <-sig:
			return nil
		case err, ok := <-sensorErr:
			if ok && err != nil {
				return err
			}
			sensorErr = nil
		case s := <-samples:
			latest = s
			haveSample = true
		case now := <-ticker.C:
			for {
				select {
				case s := <-samples:
					latest = s
					haveSample = true
				default:
					goto step
				}
			}
		step:
			if !haveSample {
				lastStep = now
				continue
			}

			dt := clampStepSeconds(now.Sub(lastStep).Seconds(), tickHz)
			lastStep = now

			ax := latest.X - neutral.X
			ay := latest.Y - neutral.Y

			dx, dy := state.Step(ax, ay, dt, cfg)
			mouseX += dx
			mouseY += dy

			if mouseX < minX {
				mouseX = minX
				state.BounceX(0.25)
			}
			if mouseX > maxX {
				mouseX = maxX
				state.BounceX(0.25)
			}
			if mouseY < minY {
				mouseY = minY
				state.BounceY(0.25)
			}
			if mouseY > maxY {
				mouseY = maxY
				state.BounceY(0.25)
			}

			if math.Abs(dx)+math.Abs(dy) > 0.01 {
				MoveMouseAbs(mouseX, mouseY)
			}
		}
	}
}
