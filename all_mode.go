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

func RunAllMode() error {
	fmt.Println("All mode (mouse + window gravity)")
	fmt.Println("Hold your laptop still for calibration...")

	if !IsAccessibilityTrusted(true) {
		return fmt.Errorf("accessibility permission is required: System Settings -> Privacy & Security -> Accessibility")
	}

	samples, sensorErr := StartSensor()
	defer StopSensor()

	neutral, err := calibrateNeutral(samples, sensorErr, 50, 3*time.Second)
	if err != nil {
		return err
	}

	mouseCfg := physics.DefaultMouseConfig
	windowCfg := physics.DefaultWindowConfig
	mouseState := &physics.State{}
	windowState := &physics.State{}
	minX, minY, maxX, maxY := MainDisplayBounds()
	mouseX, mouseY := GetMousePosition()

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

	fmt.Println("Tilting now moves mouse and windows. Ctrl+C to stop.")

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

			// Mouse movement.
			dxMouse, dyMouse := mouseState.Step(filteredAX, filteredAY, dt, mouseCfg)
			mouseX += dxMouse
			mouseY += dyMouse
			if mouseX < minX {
				mouseX = minX
				mouseState.BounceX(0.25)
			}
			if mouseX > maxX {
				mouseX = maxX
				mouseState.BounceX(0.25)
			}
			if mouseY < minY {
				mouseY = minY
				mouseState.BounceY(0.25)
			}
			if mouseY > maxY {
				mouseY = maxY
				mouseState.BounceY(0.25)
			}
			if math.Abs(dxMouse)+math.Abs(dyMouse) > 0.01 {
				MoveMouseAbs(mouseX, mouseY)
			}

			// Window movement.
			dxWindow, dyWindow := windowState.Step(filteredAX, filteredAY, dt, windowCfg)
			motionAlpha := math.Exp(-10.0 * dt)
			smoothDX = motionAlpha*smoothDX + (1-motionAlpha)*dxWindow
			smoothDY = motionAlpha*smoothDY + (1-motionAlpha)*dyWindow

			moved := 0
			if math.Abs(smoothDX)+math.Abs(smoothDY) > 0.03 {
				moved = NudgeVisibleWindows(smoothDX, smoothDY, 24)
			}

			if now.Sub(lastStatus) > 700*time.Millisecond {
				fmt.Printf("\rtilt x=%+0.3f y=%+0.3f | moved windows=%d   ", filteredAX, filteredAY, moved)
				lastStatus = now
			}
		}
	}
}
