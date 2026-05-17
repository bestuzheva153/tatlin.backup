package dns

import (
	"bufio"
	"errors"
	"fmt"
	"hash/fnv"
	"net/netip"
	"os"
	"strings"
	"sync"
)

const (
	NameserverPrefix  = "nameserver"
	DefaultShardCount = 32
)

var (
	ErrInvalidAddress = errors.New("invalid dns server address")
	ErrAlreadyExists  = errors.New("dns server already exists")
	ErrNotFound       = errors.New("dns server not found")
)

type Manager struct {
	path   string
	fileMu sync.RWMutex
	shards []sync.Mutex
}

func NewManager(path string) *Manager {
	return NewManagerWithShards(path, DefaultShardCount)
}

func NewManagerWithShards(path string, shardCount int) *Manager {
	if shardCount < 1 {
		shardCount = DefaultShardCount
	}
	return &Manager{
		path:   path,
		shards: make([]sync.Mutex, shardCount),
	}
}

func (m *Manager) List() ([]string, error) {
	m.fileMu.RLock()
	defer m.fileMu.RUnlock()

	lines, err := m.readLines()
	if err != nil {
		return nil, err
	}

	servers := make([]string, 0)
	seen := make(map[string]struct{})
	for _, line := range lines {
		server, ok := parseNameserver(line)
		if !ok {
			continue
		}
		if _, exists := seen[server]; exists {
			continue
		}
		seen[server] = struct{}{}
		servers = append(servers, server)
	}

	return servers, nil
}

func (m *Manager) Add(address string) error {
	address, err := normalizeAddress(address)
	if err != nil {
		return err
	}

	unlockAddress := m.lockAddress(address)
	defer unlockAddress()

	m.fileMu.Lock()
	defer m.fileMu.Unlock()

	lines, err := m.readLines()
	if err != nil {
		return err
	}

	for _, line := range lines {
		server, ok := parseNameserver(line)
		if ok && server == address {
			return ErrAlreadyExists
		}
	}

	lines = append(lines, fmt.Sprintf("%s %s", NameserverPrefix, address))
	return m.writeLines(lines)
}

func (m *Manager) Delete(address string) error {
	address, err := normalizeAddress(address)
	if err != nil {
		return err
	}

	unlockAddress := m.lockAddress(address)
	defer unlockAddress()

	m.fileMu.Lock()
	defer m.fileMu.Unlock()

	lines, err := m.readLines()
	if err != nil {
		return err
	}

	next := make([]string, 0, len(lines))
	deleted := false
	for _, line := range lines {
		server, ok := parseNameserver(line)
		if ok && server == address {
			deleted = true
			continue
		}
		next = append(next, line)
	}
	if !deleted {
		return ErrNotFound
	}

	return m.writeLines(next)
}

func normalizeAddress(address string) (string, error) {
	address = strings.TrimSpace(address)
	if address == "" {
		return "", ErrInvalidAddress
	}

	addr, err := netip.ParseAddr(address)
	if err != nil || !addr.IsValid() {
		return "", ErrInvalidAddress
	}

	return addr.String(), nil
}

func parseNameserver(line string) (string, bool) {
	fields := strings.Fields(line)
	if len(fields) < 2 || fields[0] != NameserverPrefix {
		return "", false
	}

	address, err := normalizeAddress(fields[1])
	if err != nil {
		return "", false
	}

	return address, true
}

func (m *Manager) lockAddress(address string) func() {
	shard := &m.shards[m.shardIndex(address)]
	shard.Lock()
	return shard.Unlock
}

func (m *Manager) shardIndex(address string) uint32 {
	hasher := fnv.New32a()
	_, _ = hasher.Write([]byte(address))
	return hasher.Sum32() % uint32(len(m.shards))
}

func (m *Manager) readLines() ([]string, error) {
	file, err := os.Open(m.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open resolv.conf: %w", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read resolv.conf: %w", err)
	}

	return lines, nil
}

func (m *Manager) writeLines(lines []string) error {
	content := strings.Join(lines, "\n")
	if len(lines) > 0 {
		content += "\n"
	}

	if err := os.WriteFile(m.path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write resolv.conf: %w", err)
	}
	return nil
}
