package main

import (
	"fmt"
	"time"
)

func calibrateNeutral(samples <-chan RawAccel, sensorErr <-chan error, count int, timeout time.Duration) (RawAccel, error) {
	var sumX, sumY, sumZ float64
	received := 0
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()

	for received < count {
		select {
		case err, ok := <-sensorErr:
			if ok && err != nil {
				return RawAccel{}, err
			}
			sensorErr = nil
		case s := <-samples:
			sumX += s.X
			sumY += s.Y
			sumZ += s.Z
			received++
		case <-deadline.C:
			return RawAccel{}, fmt.Errorf("timed out waiting for accelerometer data")
		}
	}

	return RawAccel{
		X: sumX / float64(received),
		Y: sumY / float64(received),
		Z: sumZ / float64(received),
	}, nil
}

func clampStepSeconds(dt float64, fallbackHz float64) float64 {
	if dt <= 0 || dt > 0.25 {
		return 1.0 / fallbackHz
	}
	return dt
}
