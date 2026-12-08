package sampling

import (
	"testing"
)

func TestShouldSample_Decisions(t *testing.T) {
	// Each rate is 0 or 100, so every decision is deterministic. The case
	// that should be sampled has only its own rate at 100.
	tests := []struct {
		name    string
		cfg     func() (trace, errRate, db, user, high int)
		opType  string
		opName  string
		isError bool
		want    bool
	}{
		{"default type uses trace rate", only("trace"), "http", "op", false, true},
		{"default type ignores other rates", allBut("trace"), "http", "op", false, false},
		{"db uses database rate", only("db"), "db", "op", false, true},
		{"store uses database rate", only("db"), "store", "op", false, true},
		{"query uses database rate", only("db"), "Query", "op", false, true},
		{"db ignores trace rate", allBut("db"), "db", "op", false, false},
		{"user_event uses user rate", only("user"), "user_event", "op", false, true},
		{"analytics uses user rate", only("user"), "ANALYTICS", "op", false, true},
		{"user_event ignores trace rate", allBut("user"), "user_event", "op", false, false},
		{"error uses error rate", only("err"), "http", "op", true, true},
		{"error rate beats a 0 type rate", only("err"), "db", "op", true, true},
		{"error rate 0 falls back to type rate", allBut("err"), "db", "op", true, true},
		{"error rate 0 and type rate 0 skip", only("trace"), "db", "op", true, false},
		{"high-volume name uses its rate", only("high"), "http", "Find", false, true},
		{"high-volume name beats type rate", allBut("high"), "db", "find", false, false},
		{"error beats high-volume", only("err"), "http", "Find", true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sm := &Manager{config: cfg(tt.cfg())}
			sm.config.HighVolumeEndpoints = []string{"Find"}
			for range 20 {
				if got := sm.ShouldSample(tt.opType, tt.opName, tt.isError); got != tt.want {
					t.Fatalf("ShouldSample(%q, %q, %v) = %v, want %v", tt.opType, tt.opName, tt.isError, got, tt.want)
				}
			}
		})
	}
}

// only returns rates with just the named one at 100.
func only(name string) func() (int, int, int, int, int) {
	return func() (int, int, int, int, int) { return rateSet(name, 100, 0) }
}

// allBut returns rates with every one at 100 except the named one at 0.
func allBut(name string) func() (int, int, int, int, int) {
	return func() (int, int, int, int, int) { return rateSet(name, 0, 100) }
}

func rateSet(name string, named, others int) (trace, errRate, db, user, high int) {
	pick := func(n string) int {
		if n == name {
			return named
		}
		return others
	}
	return pick("trace"), pick("err"), pick("db"), pick("user"), pick("high")
}

func TestShouldSampleAtRate_Proportion(t *testing.T) {
	const n = 20000
	hits := 0
	for range n {
		if shouldSampleAtRate(30) {
			hits++
		}
	}
	// 30% of 20000 is 6000 with a standard deviation of about 65; the
	// bounds are more than 7 deviations wide.
	if hits < 5500 || hits > 6500 {
		t.Errorf("rate 30 sampled %d of %d, want about 6000", hits, n)
	}
}

func TestInitKeepsManager_SetManagerReplaces(t *testing.T) {
	ResetGlobal()
	t.Cleanup(ResetGlobal)

	if GetManager() != nil {
		t.Fatal("GetManager should be nil after reset")
	}
	Init(cfg(100, 100, 100, 100, 100))
	first := GetManager()
	if first == nil {
		t.Fatal("Init should set a manager")
	}

	Init(cfg(0, 0, 0, 0, 0))
	if GetManager() != first {
		t.Error("a second Init should keep the existing manager")
	}
	if !first.ShouldSample("http", "op", false) {
		t.Error("the kept manager should still sample at 100")
	}

	SetManager(cfg(0, 0, 0, 0, 0))
	if GetManager() == first {
		t.Fatal("SetManager should replace the manager")
	}
	if GetManager().ShouldSample("http", "op", false) {
		t.Error("the new manager should sample at 0")
	}
}

func TestUpdateConfig_NilManager(t *testing.T) {
	var sm *Manager
	sm.UpdateConfig(cfg(0, 0, 0, 0, 0)) // must not panic
}
