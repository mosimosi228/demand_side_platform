package outbox

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/google/uuid"
)

// Record — одно списание, которое ещё может быть не проведено в Postgres.
type Record struct {
	Seq      uint64
	Bid      string
	Kind     string
	User     uuid.UUID
	Campaign uuid.UUID
	Micros   int64
}

// Log — журнал на диске этой ноды. Ставка в него не пишет.
type Log struct {
	mu      sync.Mutex
	dir     string
	pending []Record
	seen    map[string]struct{}
	next    uint64
	file    *os.File
	buf     *bufio.Writer
	seenF   *os.File
	seenBuf *bufio.Writer
}

// Open читает уже сброшенные строки и готовит дозапись.
func Open(dir string) (*Log, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	l := &Log{dir: dir, seen: map[string]struct{}{}}
	seenPath := filepath.Join(dir, "seen.log")
	pendingPath := filepath.Join(dir, "pending.log")
	if err := l.loadSeen(seenPath); err != nil {
		return nil, err
	}
	if err := l.loadPending(pendingPath); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(pendingPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	sf, err := os.OpenFile(seenPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	l.file = f
	l.buf = bufio.NewWriter(f)
	l.seenF = sf
	l.seenBuf = bufio.NewWriter(sf)
	return l, nil
}

func (l *Log) loadSeen(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		l.seen[line] = struct{}{}
	}
	return nil
}

func (l *Log) loadPending(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, line := range strings.Split(string(b), "\n") {
		rec, ok, err := parse(line)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		l.pending = append(l.pending, rec)
		l.seen[seenKey(rec.Bid, rec.Kind)] = struct{}{}
		if rec.Seq >= l.next {
			l.next = rec.Seq + 1
		}
	}
	sort.Slice(l.pending, func(i, j int) bool { return l.pending[i].Seq < l.pending[j].Seq })
	return nil
}

// Append пишет показ или клик. Повтор того же bid и вида события ничего не добавляет.
func (l *Log) Append(rec Record) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	key := seenKey(rec.Bid, rec.Kind)
	if _, ok := l.seen[key]; ok {
		return false, nil
	}
	rec.Seq = l.next
	l.next++
	if err := l.writePending(rec); err != nil {
		return false, err
	}
	if _, err := l.seenBuf.WriteString(key + "\n"); err != nil {
		return false, err
	}
	l.pending = append(l.pending, rec)
	l.seen[key] = struct{}{}
	return true, nil
}

func (l *Log) writePending(rec Record) error {
	_, err := l.buf.WriteString(format(rec) + "\n")
	return err
}

// Pending — ещё не проведённые записи в порядке seq.
func (l *Log) Pending() []Record {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Record, len(l.pending))
	copy(out, l.pending)
	return out
}

// Ack убирает проведённые seq из журнала. Ключи идемпотентности остаются.
func (l *Log) Ack(seqs map[uint64]struct{}) error {
	if len(seqs) == 0 {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	keep := make([]Record, 0, len(l.pending))
	for _, rec := range l.pending {
		if _, ok := seqs[rec.Seq]; ok {
			continue
		}
		keep = append(keep, rec)
	}
	if err := l.rewrite(keep); err != nil {
		return err
	}
	l.pending = keep
	return nil
}

func (l *Log) rewrite(rows []Record) error {
	if err := l.buf.Flush(); err != nil {
		return err
	}
	if err := l.file.Close(); err != nil {
		return err
	}
	path := filepath.Join(l.dir, "pending.log")
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	for _, rec := range rows {
		if _, err = w.WriteString(format(rec) + "\n"); err != nil {
			_ = f.Close()
			return err
		}
	}
	if err = w.Flush(); err != nil {
		_ = f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp, path); err != nil {
		return err
	}
	f, err = os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	l.file = f
	l.buf = bufio.NewWriter(f)
	return nil
}

// Sync сбрасывает буфер на диск. Уже сброшенная строка переживает повторное открытие.
func (l *Log) Sync() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.flushLocked()
}

func (l *Log) flushLocked() error {
	if err := l.buf.Flush(); err != nil {
		return err
	}
	if err := l.file.Sync(); err != nil {
		return err
	}
	if err := l.seenBuf.Flush(); err != nil {
		return err
	}
	return l.seenF.Sync()
}

// Close сбрасывает буфер и закрывает файлы.
func (l *Log) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.flushLocked(); err != nil {
		return err
	}
	err1 := l.file.Close()
	err2 := l.seenF.Close()
	if err1 != nil {
		return err1
	}
	return err2
}

func seenKey(bid, kind string) string {
	return bid + "\t" + kind
}

func format(rec Record) string {
	return fmt.Sprintf("%d\t%s\t%s\t%s\t%s\t%d", rec.Seq, rec.Bid, rec.Kind, rec.User, rec.Campaign, rec.Micros)
}

func parse(line string) (Record, bool, error) {
	line = strings.TrimSpace(line)
	if line == "" {
		return Record{}, false, nil
	}
	parts := strings.Split(line, "\t")
	if len(parts) != 6 {
		return Record{}, false, fmt.Errorf("outbox: bad line")
	}
	seq, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return Record{}, false, err
	}
	user, err := uuid.Parse(parts[3])
	if err != nil {
		return Record{}, false, err
	}
	campaign, err := uuid.Parse(parts[4])
	if err != nil {
		return Record{}, false, err
	}
	micros, err := strconv.ParseInt(parts[5], 10, 64)
	if err != nil {
		return Record{}, false, err
	}
	return Record{Seq: seq, Bid: parts[1], Kind: parts[2], User: user, Campaign: campaign, Micros: micros}, true, nil
}
