package dns

import (
	"bufio"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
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

	return m.appendLine(fmt.Sprintf("%s %s", NameserverPrefix, address))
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

	return m.replaceLines(next)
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

func (m *Manager) appendLine(line string) error {
	needsNewline, err := m.needsNewlineBeforeAppend()
	if err != nil {
		return err
	}

	file, err := os.OpenFile(m.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open resolv.conf for append: %w", err)
	}

	content := line + "\n"
	if needsNewline {
		content = "\n" + content
	}

	if n, err := io.WriteString(file, content); err != nil {
		_ = file.Close()
		return fmt.Errorf("append resolv.conf: %w", err)
	} else if n != len(content) {
		_ = file.Close()
		return fmt.Errorf("append resolv.conf: %w", io.ErrShortWrite)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return fmt.Errorf("sync resolv.conf: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close resolv.conf: %w", err)
	}
	return syncDir(filepath.Dir(m.path))
}

func (m *Manager) needsNewlineBeforeAppend() (bool, error) {
	file, err := os.Open(m.path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("open resolv.conf: %w", err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return false, fmt.Errorf("stat resolv.conf: %w", err)
	}
	if info.Size() == 0 {
		return false, nil
	}

	if _, err := file.Seek(-1, io.SeekEnd); err != nil {
		return false, fmt.Errorf("seek resolv.conf: %w", err)
	}

	var last [1]byte
	if _, err := file.Read(last[:]); err != nil {
		return false, fmt.Errorf("read resolv.conf tail: %w", err)
	}
	return last[0] != '\n', nil
}

func (m *Manager) replaceLines(lines []string) error {
	content := strings.Join(lines, "\n")
	if len(lines) > 0 {
		content += "\n"
	}

	if err := writeFileAtomic(m.path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write resolv.conf: %w", err)
	}
	return nil
}

func writeFileAtomic(path string, content []byte, perm os.FileMode) error {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("resolve target: %w", err)
	}

	dir := filepath.Dir(path)
	base := filepath.Base(path)

	if info, err := os.Stat(path); err == nil {
		perm = info.Mode().Perm()
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("stat target: %w", err)
	}

	file, err := os.CreateTemp(dir, "."+base+".tmp-")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := file.Name()
	removeTemp := true
	defer func() {
		if removeTemp {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := file.Chmod(perm); err != nil {
		_ = file.Close()
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if n, err := file.Write(content); err != nil {
		_ = file.Close()
		return fmt.Errorf("write temp file: %w", err)
	} else if n != len(content) {
		_ = file.Close()
		return fmt.Errorf("write temp file: %w", io.ErrShortWrite)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("rename temp file: %w", err)
	}
	removeTemp = false

	if err := syncDir(dir); err != nil {
		return fmt.Errorf("sync parent dir: %w", err)
	}
	return nil
}

func syncDir(path string) error {
	if runtime.GOOS == "windows" {
		return nil
	}

	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
