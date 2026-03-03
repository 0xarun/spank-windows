package safety

func ClampVolume(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 0.8 {
		return 0.8
	}
	return v
}
