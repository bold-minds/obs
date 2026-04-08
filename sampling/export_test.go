package sampling

// ResetGlobal resets the global sampling manager for test isolation.
func ResetGlobal() {
	globalMu.Lock()
	defer globalMu.Unlock()
	samplingManager = nil
}
