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

func RunWindowMode() error {
	return runWindowTiltMode(
		"Window gravity mode",
		"Tilting now moves visible windows. Ctrl+C to stop.",
		func(dx, dy float64) int { return NudgeVisibleWindows(dx, dy, 24) },
	)
}

func RunFocusedWindowMode() error {
	return runWindowTiltMode(
		"Focused window mode",
		"Tilting now moves only the active window. Ctrl+C to stop.",
		func(dx, dy float64) int {
			if NudgeFocusedWindow(dx, dy) {
				return 1
			}
			return 0
		},
	)
}

func runWindowTiltMode(title, help string, mover func(dx, dy float64) int) error {
	fmt.Println(title)
	fmt.Println("Hold your laptop still for calibration...")

	if mover == nil {
		return fmt.Errorf("no window mover configured")
	}
	if !IsAccessibilityTrusted(true) {
		return fmt.Errorf("accessibility permission is required: System Settings -> Privacy & Security -> Accessibility")
	}

	samples, sensorErr := StartSensor()
	defer StopSensor()

	neutral, err := calibrateNeutral(samples, sensorErr, 50, 3*time.Second)
	if err != nil {
		return err
	}

	cfg := physics.DefaultWindowConfig
	state := &physics.State{}
	tickHz := 60.0
	ticker := time.NewTicker(time.Duration(float64(time.Second) / tickHz))
	defer ticker.Stop()
	lastStep := time.Now()

	var latest RawAccel
	var haveSample bool
	var filteredAX float64
	var filteredAY float64
	var smoothDX float64
	var smoothDY float64
	lastStatus := time.Now()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	fmt.Println(help)

	for {
		select {
		case <-sig:
			fmt.Println("\nExited.")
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

			rawAX := latest.X - neutral.X
			rawAY := latest.Y - neutral.Y

			accelAlpha := math.Exp(-8.0 * dt)
			filteredAX = accelAlpha*filteredAX + (1-accelAlpha)*rawAX
			filteredAY = accelAlpha*filteredAY + (1-accelAlpha)*rawAY

			dx, dy := state.Step(filteredAX, filteredAY, dt, cfg)

			motionAlpha := math.Exp(-10.0 * dt)
			smoothDX = motionAlpha*smoothDX + (1-motionAlpha)*dx
			smoothDY = motionAlpha*smoothDY + (1-motionAlpha)*dy

			moved := 0
			if math.Abs(smoothDX)+math.Abs(smoothDY) > 0.03 {
				moved = mover(smoothDX, smoothDY)
			}

			if now.Sub(lastStatus) > 700*time.Millisecond {
				fmt.Printf("\rtilt x=%+0.3f y=%+0.3f | moved windows=%d   ", filteredAX, filteredAY, moved)
				lastStatus = now
			}
		}
	}
}
