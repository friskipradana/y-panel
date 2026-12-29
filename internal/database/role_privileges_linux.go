//go:build linux

package database

import (
	"context"
	"log"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

var validRoleIdentRe = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_-]{0,62}$`)

// EnsureRoleCreateDB grants CREATEDB to Reneo's connected PostgreSQL role on local Linux hosts
// when running as root so superadmins can create databases from DBX and shared apps without manual psql.
func (m *Manager) EnsureRoleCreateDB() {
	if m == nil || m.db == nil || os.Geteuid() != 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var roleName string
	var hasCreateDB bool
	err := m.db.QueryRowContext(ctx, `SELECT current_user, COALESCE((SELECT rolcreatedb FROM pg_roles WHERE rolname = current_user), false)`).Scan(&roleName, &hasCreateDB)
	if err != nil || hasCreateDB {
		return
	}
	roleName = strings.TrimSpace(roleName)
	if !validRoleIdentRe.MatchString(roleName) {
		return
	}

	sqlStmt := `ALTER ROLE "` + roleName + `" WITH CREATEDB;`
	execCtx, execCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer execCancel()

	var cmd *exec.Cmd
	if _, lookErr := exec.LookPath("runuser"); lookErr == nil {
		cmd = exec.CommandContext(execCtx, "runuser", "-u", "postgres", "--", "psql", "-v", "ON_ERROR_STOP=1", "-c", sqlStmt)
	} else {
		cmd = exec.CommandContext(execCtx, "sudo", "-u", "postgres", "psql", "-v", "ON_ERROR_STOP=1", "-c", sqlStmt)
	}
	if out, runErr := cmd.CombinedOutput(); runErr != nil {
		log.Printf("[database] could not auto-grant CREATEDB to role %q: %v (%s)", roleName, runErr, strings.TrimSpace(string(out)))
		return
	}
	log.Printf("[database] granted CREATEDB to panel role %q", roleName)
}
