package integrations

import (
	"context"
	"strings"
	"time"

	"chessnexus/internal/storage"
)

type HistoryResult struct {
	Platform string `json:"platform"`
	Username string `json:"username"`
	Added    int    `json:"added"`
	Known    int    `json:"known"`
	Skipped  int    `json:"skipped"`
	Error    string `json:"error"`
}

func (s *Service) CancelHistory() {
	s.historyMu.Lock()
	defer s.historyMu.Unlock()
	if s.historyCancel != nil {
		s.historyCancel()
	}
}

// A full import never changes account links, cursors or the live analysis task.
func (s *Service) ImportHistory(parent context.Context, platform, username, contact string, progress func(HistoryResult)) (HistoryResult, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	result := HistoryResult{Platform: platform, Username: username}
	lock := s.locks[platform]
	if lock == nil || !usernamePattern.MatchString(username) {
		return result, ErrInvalidAccount
	}
	if !lock.TryLock() {
		return result, ErrBusy
	}
	defer lock.Unlock()
	s.historyMu.Lock()
	if s.historyCancel != nil {
		s.historyMu.Unlock()
		return result, ErrBusy
	}
	ctx, cancel := context.WithTimeout(parent, 90*time.Minute)
	s.historyCancel = cancel
	s.historyMu.Unlock()
	defer func() { cancel(); s.historyMu.Lock(); s.historyCancel = nil; s.historyMu.Unlock() }()
	var last time.Time
	notify := func() {
		if progress != nil && time.Since(last) >= 300*time.Millisecond {
			progress(result)
			last = time.Now()
		}
	}
	skip := func() { result.Skipped++; notify() }
	emit := func(game storage.ExternalChessGame) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		added, err := s.store.SaveExternalChessGame(ctx, platform, game)
		if err != nil {
			return err
		}
		if added {
			result.Added++
		} else {
			result.Known++
		}
		notify()
		return nil
	}
	var err error
	if platform == "chesscom" {
		err = s.chesscom.ImportHistory(ctx, username, contact, emit, skip)
	} else {
		err = s.lichess.history(ctx, username, emit, skip)
	}
	// Individual games are committed, even if a later archive fails.
	if err != nil {
		result.Error = err.Error()
	}
	return result, nil
}
