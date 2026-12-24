package environment

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

type EnvManager struct {
	mu      sync.RWMutex
	values  map[string]string
	envPath string
}

func NewEnvManager(path string) (*EnvManager, error) {
	return loadManager(path, false)
}

func LoadOptional(path string) (*EnvManager, error) {
	return loadManager(path, true)
}

func loadManager(path string, optional bool) (*EnvManager, error) {
	if path == "" {
		path = ".env"
	}
	manager := &EnvManager{envPath: path}
	if err := manager.Load(); err != nil && !(optional && os.IsNotExist(err)) {
		return nil, err
	}
	return manager, nil
}

func (m *EnvManager) Load() error {
	file, err := os.Open(m.envPath)
	if err != nil {
		return err
	}
	defer file.Close()
	return m.LoadFrom(file)
}

func (m *EnvManager) LoadFrom(reader io.Reader) error {

	values := make(map[string]string)
	scanner := bufio.NewScanner(reader)
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}

		key, raw, ok := strings.Cut(text, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" || strings.ContainsAny(key, " \t#") {
			return fmt.Errorf("%s:%d: expected KEY=value", m.envPath, line)
		}

		value := strings.TrimSpace(raw)
		if strings.HasPrefix(value, "'") || strings.HasPrefix(value, `"`) {
			content, rest, closed := strings.Cut(value[1:], value[:1])
			rest = strings.TrimSpace(rest)
			if !closed || (rest != "" && !strings.HasPrefix(rest, "#")) {
				return fmt.Errorf("%s:%d: invalid quoted value", m.envPath, line)
			}
			value = content
		} else {
			for i, char := range raw {
				if char == '#' && i > 0 && (raw[i-1] == ' ' || raw[i-1] == '\t') {
					value = strings.TrimSpace(raw[:i])
					break
				}
			}
		}
		values[key] = value
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("failed to read %s: %w", m.envPath, err)
	}

	m.mu.Lock()
	m.values = values
	m.mu.Unlock()
	return nil
}

func (m *EnvManager) Get(key string) string {
	value, _ := m.Lookup(key)
	return value
}

func (m *EnvManager) Lookup(key string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.values[key]
	return value, ok
}
