package chaos

import (
	"bufio"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Config struct {
	Chaos ChaosConfig
}

type ChaosConfig struct {
	Latency LatencyConfig
	CPU     CPUConfig
	Errors  ErrorConfig
	Network NetworkConfig
}

type LatencyConfig struct {
	Enabled bool
	MinMS   int
	MaxMS   int
}

type CPUConfig struct {
	Enabled        bool
	Cores          int
	BurnPercentage int
}

type ErrorConfig struct {
	Enabled bool
	Rate    float64
}

type NetworkConfig struct {
	Enabled  bool
	DropRate float64
}

type Runtime struct {
	mu     sync.RWMutex
	config Config
	rand   *rand.Rand
}

func NewRuntime() *Runtime {
	return &Runtime{rand: rand.New(rand.NewSource(time.Now().UnixNano()))}
}

func (r *Runtime) Load(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	cfg := Config{}
	section := ""
	s := bufio.NewScanner(file)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasSuffix(line, ":") {
			key := strings.TrimSuffix(line, ":")
			switch key {
			case "latency", "cpu", "errors", "network":
				section = key
			}
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		value = strings.Trim(value, "\"'")
		applyKV(&cfg, section, key, value)
	}
	if err := s.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	r.config = cfg
	r.mu.Unlock()
	return nil
}

func applyKV(cfg *Config, section, key, value string) {
	toBool := func(v string) bool { return strings.EqualFold(v, "true") }
	toInt := func(v string) int {
		n, _ := strconv.Atoi(v)
		return n
	}
	toFloat := func(v string) float64 {
		n, _ := strconv.ParseFloat(v, 64)
		return n
	}

	switch section {
	case "latency":
		switch key {
		case "enabled":
			cfg.Chaos.Latency.Enabled = toBool(value)
		case "min_ms":
			cfg.Chaos.Latency.MinMS = toInt(value)
		case "max_ms":
			cfg.Chaos.Latency.MaxMS = toInt(value)
		}
	case "cpu":
		switch key {
		case "enabled":
			cfg.Chaos.CPU.Enabled = toBool(value)
		case "cores":
			cfg.Chaos.CPU.Cores = toInt(value)
		case "burn_percentage":
			cfg.Chaos.CPU.BurnPercentage = toInt(value)
		}
	case "errors":
		switch key {
		case "enabled":
			cfg.Chaos.Errors.Enabled = toBool(value)
		case "rate":
			cfg.Chaos.Errors.Rate = toFloat(value)
		}
	case "network":
		switch key {
		case "enabled":
			cfg.Chaos.Network.Enabled = toBool(value)
		case "drop_rate":
			cfg.Chaos.Network.DropRate = toFloat(value)
		}
	}
}

func (r *Runtime) Snapshot() Config {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.config
}

func (r *Runtime) InjectLatency() time.Duration {
	cfg := r.Snapshot().Chaos.Latency
	if !cfg.Enabled || cfg.MaxMS <= 0 || cfg.MaxMS < cfg.MinMS {
		return 0
	}
	ms := cfg.MinMS + r.rand.Intn(cfg.MaxMS-cfg.MinMS+1)
	return time.Duration(ms) * time.Millisecond
}

func (r *Runtime) ShouldError() bool {
	cfg := r.Snapshot().Chaos.Errors
	if !cfg.Enabled || cfg.Rate <= 0 {
		return false
	}
	return r.rand.Float64() < cfg.Rate
}
