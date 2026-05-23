package store

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"

	"points-api/model"
)

var (
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrHistoryNotFound     = errors.New("history not found")
	ErrCancelAddNotAllowed = errors.New("cannot cancel an add transaction")
	ErrAlreadyCanceled     = errors.New("already canceled")
)

type Store struct {
	mu       sync.RWMutex
	balances map[string]int
	history  []model.PointHistory
}

func New() *Store {
	return &Store{
		balances: make(map[string]int),
		history:  make([]model.PointHistory, 0),
	}
}

func (s *Store) AddPoints(userID string, amount int, reason string) (model.PointHistory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.balances[userID] += amount
	h := model.PointHistory{
		HistoryID: newID(),
		UserID:    userID,
		Type:      "add",
		Amount:    amount,
		Reason:    reason,
		CreatedAt: time.Now(),
	}
	s.history = append(s.history, h)
	return h, nil
}

func (s *Store) UsePoints(userID string, amount int, reason string) (model.PointHistory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.balances[userID] < amount {
		return model.PointHistory{}, ErrInsufficientBalance
	}
	s.balances[userID] -= amount
	h := model.PointHistory{
		HistoryID: newID(),
		UserID:    userID,
		Type:      "use",
		Amount:    amount,
		Reason:    reason,
		CreatedAt: time.Now(),
	}
	s.history = append(s.history, h)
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
			cancel := model.PointHistory{
				HistoryID: newID(),
				UserID:    userID,
				Type:      "cancel",
				Amount:    h.Amount,
				Reason:    reason,
				CreatedAt: time.Now(),
			}
			s.history[i].CancelHistoryID = &cancel.HistoryID
			s.history = append(s.history, cancel)
			s.balances[userID] += h.Amount
			return cancel, nil
		}
	}
	return model.PointHistory{}, ErrHistoryNotFound
}

func (s *Store) GetBalance(userID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.balances[userID]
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

func newID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	s := hex.EncodeToString(b)
	return s[0:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:32]
}
