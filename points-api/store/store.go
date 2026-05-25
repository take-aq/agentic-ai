package store

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sort"
	"sync"
	"time"

	"points-api/model"
)

var (
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrHistoryNotFound     = errors.New("history not found")
	ErrCancelAddNotAllowed = errors.New("cannot cancel an add transaction")
	ErrAlreadyCanceled     = errors.New("already canceled")
	ErrPointsExpired       = errors.New("points expired")
)

// lot is a single grant of points with its own expiry and remaining balance.
type lot struct {
	addHistoryID string
	createdAt    time.Time
	expiresAt    *time.Time
	remaining    int
}

// consumption records how much a use transaction drew from a given lot.
type consumption struct {
	addHistoryID string
	amount       int
}

type Store struct {
	mu       sync.RWMutex
	lots     map[string][]*lot        // userID -> grant lots, in creation order
	consumed map[string][]consumption // use historyID -> breakdown of consumed lots
	history  []model.PointHistory
}

func New() *Store {
	return &Store{
		lots:     make(map[string][]*lot),
		consumed: make(map[string][]consumption),
		history:  make([]model.PointHistory, 0),
	}
}

func (s *Store) AddPoints(userID string, amount int, reason string, expiresAt *time.Time) (model.PointHistory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	h := model.PointHistory{
		HistoryID: newID(),
		UserID:    userID,
		Type:      "add",
		Amount:    amount,
		Reason:    reason,
		CreatedAt: time.Now(),
		ExpiresAt: expiresAt,
	}
	s.history = append(s.history, h)
	s.lots[userID] = append(s.lots[userID], &lot{
		addHistoryID: h.HistoryID,
		createdAt:    h.CreatedAt,
		expiresAt:    expiresAt,
		remaining:    amount,
	})
	return h, nil
}

func (s *Store) UsePoints(userID string, amount int, reason string) (model.PointHistory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	usable := s.usableLots(userID, now)

	total := 0
	for _, l := range usable {
		total += l.remaining
	}
	if total < amount {
		return model.PointHistory{}, ErrInsufficientBalance
	}

	h := model.PointHistory{
		HistoryID: newID(),
		UserID:    userID,
		Type:      "use",
		Amount:    amount,
		Reason:    reason,
		CreatedAt: now,
	}

	left := amount
	breakdown := make([]consumption, 0)
	for _, l := range usable {
		if left == 0 {
			break
		}
		take := min(l.remaining, left)
		l.remaining -= take
		left -= take
		breakdown = append(breakdown, consumption{addHistoryID: l.addHistoryID, amount: take})
	}

	s.history = append(s.history, h)
	s.consumed[h.HistoryID] = breakdown
	return h, nil
}

func (s *Store) CancelPoints(userID, historyID, reason string) (model.PointHistory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, h := range s.history {
		if h.HistoryID != historyID || h.UserID != userID {
			continue
		}
		switch h.Type {
		case "add":
			return model.PointHistory{}, ErrCancelAddNotAllowed
		case "cancel":
			return model.PointHistory{}, ErrAlreadyCanceled
		case "use":
			if h.CancelHistoryID != nil {
				return model.PointHistory{}, ErrAlreadyCanceled
			}
			now := time.Now()
			breakdown := s.consumed[historyID]
			for _, c := range breakdown {
				l := s.findLot(userID, c.addHistoryID)
				if isExpired(l.expiresAt, now) {
					return model.PointHistory{}, ErrPointsExpired
				}
			}
			for _, c := range breakdown {
				s.findLot(userID, c.addHistoryID).remaining += c.amount
			}
			cancel := model.PointHistory{
				HistoryID: newID(),
				UserID:    userID,
				Type:      "cancel",
				Amount:    h.Amount,
				Reason:    reason,
				CreatedAt: now,
			}
			s.history[i].CancelHistoryID = &cancel.HistoryID
			s.history = append(s.history, cancel)
			return cancel, nil
		}
	}
	return model.PointHistory{}, ErrHistoryNotFound
}

func (s *Store) GetBalance(userID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	now := time.Now()
	total := 0
	for _, l := range s.lots[userID] {
		if l.remaining <= 0 || isExpired(l.expiresAt, now) {
			continue
		}
		total += l.remaining
	}
	return total
}

func (s *Store) GetHistory(userID string) []model.PointHistory {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]model.PointHistory, 0)
	for _, h := range s.history {
		if h.UserID == userID {
			result = append(result, h)
		}
	}
	return result
}

// usableLots returns lots with a positive, non-expired balance, sorted by
// consumption priority: soonest expiry first, no-expiry last, ties broken by
// creation order.
func (s *Store) usableLots(userID string, now time.Time) []*lot {
	usable := make([]*lot, 0)
	for _, l := range s.lots[userID] {
		if l.remaining <= 0 || isExpired(l.expiresAt, now) {
			continue
		}
		usable = append(usable, l)
	}
	sort.SliceStable(usable, func(i, j int) bool {
		ei, ej := usable[i].expiresAt, usable[j].expiresAt
		switch {
		case ei == nil && ej == nil:
			return usable[i].createdAt.Before(usable[j].createdAt)
		case ei == nil:
			return false
		case ej == nil:
			return true
		case !ei.Equal(*ej):
			return ei.Before(*ej)
		default:
			return usable[i].createdAt.Before(usable[j].createdAt)
		}
	})
	return usable
}

func (s *Store) findLot(userID, addHistoryID string) *lot {
	for _, l := range s.lots[userID] {
		if l.addHistoryID == addHistoryID {
			return l
		}
	}
	return nil
}

// isExpired reports whether a lot with the given expiry is expired at now.
// A nil expiry never expires; expiry is reached once now is at or past it.
func isExpired(expiresAt *time.Time, now time.Time) bool {
	return expiresAt != nil && !expiresAt.After(now)
}

func newID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	s := hex.EncodeToString(b)
	return s[0:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:32]
}
