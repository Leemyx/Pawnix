package integrations

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"chessnexus/internal/pubapi"
	"chessnexus/internal/storage"
)

var (
	ErrInvalidAccount = errors.New("enter a valid Chess.com or Lichess username")
	ErrBusy           = errors.New("this account is already syncing")
	usernamePattern   = regexp.MustCompile("^[a-z0-9_-]{1,50}$")
)

const (
	SyncInterval   = 10 * time.Minute
	ManualCooldown = 30 * time.Second
)

type SyncResult struct {
	Cooldown      bool   `json:"cooldown,omitempty"`
	Platform      string `json:"platform"`
	ImportedCount int    `json:"importedCount"`
	LastSyncedAt  int64  `json:"lastSyncedAt"`
	Error         string `json:"error,omitempty"`
}

type Service struct {
	historyMu     sync.Mutex
	historyCancel context.CancelFunc
	store         *storage.Store
	chesscom      *pubapi.Client
	lichess       *lichessClient
	locks         map[string]*sync.Mutex
	changed       func(SyncResult)
}

func New(store *storage.Store, chesscom *pubapi.Client, changed func(SyncResult)) *Service {
	return &Service{store: store, chesscom: chesscom, lichess: newLichessClient(), locks: map[string]*sync.Mutex{
		"chesscom": {}, "lichess": {},
	}, changed: changed}
}

func (s *Service) Accounts(ctx context.Context) ([]storage.LinkedChessAccount, error) {
	return s.store.LinkedChessAccounts(ctx)
}

func (s *Service) Link(ctx context.Context, platform, username string) (SyncResult, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	lock := s.locks[platform]
	if lock == nil || !usernamePattern.MatchString(username) {
		return SyncResult{}, ErrInvalidAccount
	}
	if !lock.TryLock() {
		return SyncResult{}, ErrBusy
	}
	defer lock.Unlock()
	validation, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	var err error
	if platform == "chesscom" {
		err = s.chesscom.ValidateAccount(validation, username)
		if errors.Is(err, pubapi.ErrNotFound) {
			err = fmt.Errorf("Chess.com username was not found: %w", ErrNotFound)
		}
	} else {
		err = s.lichess.validate(validation, username)
	}
	if err != nil {
		return SyncResult{}, err
	}
	if err := s.store.LinkChessAccount(ctx, platform, username); err != nil {
		return SyncResult{}, err
	}
	accounts, err := s.Accounts(ctx)
	if err != nil {
		return SyncResult{}, err
	}
	for _, account := range accounts {
		if account.Platform == platform {
			return s.syncAccount(ctx, account, ManualCooldown), nil
		}
	}
	return SyncResult{}, errors.New("linked account could not be read")
}

func (s *Service) Unlink(ctx context.Context, platform string) error {
	lock := s.locks[platform]
	if lock == nil {
		return ErrInvalidAccount
	}
	if !lock.TryLock() {
		return ErrBusy
	}
	defer lock.Unlock()
	return s.store.UnlinkChessAccount(ctx, platform)
}

func (s *Service) SyncAll(ctx context.Context, interval time.Duration) ([]SyncResult, error) {
	accounts, err := s.Accounts(ctx)
	if err != nil {
		return nil, err
	}
	results := make([]SyncResult, 0, len(accounts))
	for _, account := range accounts {
		if err := ctx.Err(); err != nil {
			return results, err
		}
		lock := s.locks[account.Platform]
		if !lock.TryLock() {
			continue
		}
		// Read again after locking. The user may have changed the link since enumeration.
		current, err := s.Accounts(ctx)
		if err == nil {
			for _, a := range current {
				if a.Platform == account.Platform {
					results = append(results, s.syncAccount(ctx, a, interval))
					break
				}
			}
		}
		lock.Unlock()
		if err != nil {
			return results, err
		}
	}
	return results, nil
}

func (s *Service) syncAccount(ctx context.Context, a storage.LinkedChessAccount, interval time.Duration) (result SyncResult) {
	result = SyncResult{Platform: a.Platform, LastSyncedAt: a.LastSyncedAt}
	now := time.Now()
	if a.LastSyncedAt > 0 && now.Sub(time.UnixMilli(a.LastSyncedAt)) < interval {
		result.Cooldown = true
		return result
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	a.Status, a.LastError = "syncing", ""
	if err := s.store.SaveChessSyncStatus(ctx, a); err != nil {
		result.Error = err.Error()
		return result
	}
	if s.changed != nil {
		s.changed(result)
	}
	emit := func(game storage.ExternalChessGame) error {
		added, err := s.store.SaveExternalChessGame(ctx, a.Platform, game)
		if added {
			result.ImportedCount++
		}
		return err
	}
	var err error
	if a.Platform == "chesscom" {
		a.LastArchiveMonth, err = s.chesscom.SyncArchives(ctx, a.Username, a.LastArchiveMonth, emit)
	} else {
		a.SinceMS, err = s.lichess.sync(ctx, a.Username, a.SinceMS, now, emit)
	}
	if err != nil {
		a.Status, a.LastError = "error", err.Error()
		result.Error = a.LastError
	} else {
		a.Status, a.LastSyncedAt = "idle", time.Now().UnixMilli()
	}
	// Clear syncing even after a canceled request.
	cleanup, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer stop()
	if err := s.store.SaveChessSyncStatus(cleanup, a); err != nil {
		result.Error = err.Error()
	} else {
		result.LastSyncedAt = a.LastSyncedAt
	}
	if s.changed != nil {
		s.changed(result)
	}
	return result
}

func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(SyncInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _ = s.SyncAll(ctx, SyncInterval)
		}
	}
}
