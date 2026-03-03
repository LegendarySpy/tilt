package physics

import "math"

type Config struct {
	Gain          float64
	Damping       float64
	Deadzone      float64
	MaxSpeed      float64
	BoostGain     float64
	BoostMaxSpeed float64
	BoostRange    float64
	BoostExponent float64
}

var DefaultMouseConfig = Config{
	Gain:          2200,
	Damping:       4.2,
	Deadzone:      0.01,
	MaxSpeed:      2600,
	BoostGain:     0,
	BoostMaxSpeed: 0,
	BoostRange:    0.3,
	BoostExponent: 1.0,
}

var DefaultWindowConfig = Config{
	Gain:          1000,
	Damping:       3.5,
	Deadzone:      0.012,
	MaxSpeed:      1600,
	BoostGain:     2600,
	BoostMaxSpeed: 5200,
	BoostRange:    0.35,
	BoostExponent: 1.35,
}

type State struct {
	VelX float64
	VelY float64
}

func (s *State) Step(accelX, accelY, dt float64, cfg Config) (dx, dy float64) {
	if dt <= 0 {
		return 0, 0
	}

	if math.Abs(accelX) < cfg.Deadzone {
		accelX = 0
	}
	if math.Abs(accelY) < cfg.Deadzone {
		accelY = 0
	}

	boost := 0.0
	if cfg.BoostRange > 0 {
		mag := math.Hypot(accelX, accelY)
		normalized := mag / cfg.BoostRange
		if normalized > 1 {
			normalized = 1
		}
		if cfg.BoostExponent <= 0 {
			cfg.BoostExponent = 1
		}
		boost = math.Pow(normalized, cfg.BoostExponent)
	}

	gain := cfg.Gain + cfg.BoostGain*boost
	maxSpeed := cfg.MaxSpeed + cfg.BoostMaxSpeed*boost

	s.VelX += accelX * gain * dt
	s.VelY += -accelY * gain * dt

	decay := math.Exp(-cfg.Damping * dt)
	s.VelX *= decay
	s.VelY *= decay

	speed := math.Hypot(s.VelX, s.VelY)
	if speed > maxSpeed && speed > 0 {
		scale := maxSpeed / speed
		s.VelX *= scale
		s.VelY *= scale
	}

	return s.VelX * dt, s.VelY * dt
}

func (s *State) BounceX(restitution float64) {
	s.VelX = -s.VelX * restitution
}

func (s *State) BounceY(restitution float64) {
	s.VelY = -s.VelY * restitution
}
