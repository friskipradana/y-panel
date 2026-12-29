//go:build !linux

package database

// EnsureRoleCreateDB is a no-op outside Linux hosts.
func (m *Manager) EnsureRoleCreateDB() {}
