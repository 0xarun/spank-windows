package engine

// Threshold returns true when amplitude exceeds a dynamic threshold.
func Threshold(amplitude, baseline, sensitivity float64) bool {
	if baseline < 0.0001 {
		baseline = 0.0001
	}
	return amplitude >= baseline*sensitivity
}
