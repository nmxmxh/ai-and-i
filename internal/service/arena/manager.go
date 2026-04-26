package arena

import (
	"context"
	"log/slog"
	"sync"
)

// Manager manages multiple cognitive arenas for different sessions
type Manager struct {
	mu     sync.RWMutex
	arenas map[int64]*Arena // sessionID -> Arena
	logger *slog.Logger
}

// NewManager creates a new arena manager
func NewManager(logger *slog.Logger) *Manager {
	return &Manager{
		arenas: make(map[int64]*Arena),
		logger: logger,
	}
}

// GetOrCreate returns an existing arena or creates a new one
func (m *Manager) GetOrCreate(ctx context.Context, sessionID, userID int64, title, sessionType, purpose string) *Arena {
	m.mu.Lock()
	defer m.mu.Unlock()

	if arena, ok := m.arenas[sessionID]; ok {
		return arena
	}

	arena := NewArena(sessionID, userID, title, sessionType, purpose)
	m.arenas[sessionID] = arena

	m.logger.Info("arena created",
		"session_id", sessionID,
		"user_id", userID,
		"title", title,
	)

	return arena
}

// Get returns an existing arena or nil
func (m *Manager) Get(sessionID int64) *Arena {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.arenas[sessionID]
}

// Close removes an arena from the manager
func (m *Manager) Close(sessionID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.arenas[sessionID]; ok {
		delete(m.arenas, sessionID)
		m.logger.Info("arena closed", "session_id", sessionID)
	}
}

// Stats returns statistics for all arenas
func (m *Manager) Stats() map[int64]ArenaStats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := make(map[int64]ArenaStats)
	for sessionID, arena := range m.arenas {
		stats[sessionID] = arena.Stats()
	}
	return stats
}

// Count returns the number of active arenas
func (m *Manager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.arenas)
}
