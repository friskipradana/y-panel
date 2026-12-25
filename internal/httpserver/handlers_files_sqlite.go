package httpserver

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

const sqliteMagicHeader = "SQLite format 3\x00"

type sqliteTableInfo struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	RowCount int64  `json:"rowCount"`
	SQL      string `json:"sql"`
}

type sqliteColumnInfo struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	NotNull    bool   `json:"notNull"`
	PrimaryKey bool   `json:"primaryKey"`
}

type sqliteTablesResponse struct {
	Path      string            `json:"path"`
	Name      string            `json:"name"`
	SizeBytes int64             `json:"sizeBytes"`
	Tables    []sqliteTableInfo `json:"tables"`
}

type sqliteTableRowsResponse struct {
	Table     string             `json:"table"`
	SchemaSQL string             `json:"schemaSql"`
	Columns   []sqliteColumnInfo `json:"columns"`
	Rows      [][]any            `json:"rows"`
	Total     int64              `json:"total"`
	Page      int                `json:"page"`
	Limit     int                `json:"limit"`
}

type sqliteQueryResponse struct {
	Columns    []string `json:"columns"`
	Rows       [][]any  `json:"rows"`
	RowCount   int      `json:"rowCount"`
	Truncated  bool     `json:"truncated"`
	DurationMs int64    `json:"durationMs"`
}

func quoteSQLiteIdent(ident string) string {
	return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
}

func openReadOnlySQLite(cleanPath string) (*sql.DB, os.FileInfo, error) {
	info, err := os.Stat(cleanPath)
	if err != nil {
		return nil, nil, err
	}
	if info.IsDir() {
		return nil, nil, errors.New("path adalah direktori, bukan file database SQLite")
	}

	f, err := os.Open(cleanPath)
	if err != nil {
		return nil, nil, err
	}
	header := make([]byte, len(sqliteMagicHeader))
	n, readErr := io.ReadFull(f, header)
	_ = f.Close()
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		return nil, nil, fmt.Errorf("gagal membaca header file: %w", readErr)
	}
	if n < len(sqliteMagicHeader) || !bytes.Equal(header, []byte(sqliteMagicHeader)) {
		return nil, nil, errors.New("file ini bukan database SQLite 3 yang valid")
	}

	uri := "file:" + filepath.ToSlash(cleanPath) + "?mode=ro&_pragma=busy_timeout(3000)&_pragma=query_only(1)"
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return nil, nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, nil, fmt.Errorf("gagal membuka database SQLite: %w", err)
	}
	return db, info, nil
}

func formatSQLiteValue(v any) any {
	if v == nil {
		return nil
	}
	switch x := v.(type) {
	case []byte:
		if utf8.Valid(x) && isPrintableBytes(x) {
			return string(x)
		}
		return fmt.Sprintf("[BLOB %d B]", len(x))
	case time.Time:
		return x.Format(time.RFC3339)
	default:
		return x
	}
}

func isPrintableBytes(b []byte) bool {
	for _, r := range string(b) {
		if r == '\n' || r == '\r' || r == '\t' {
			continue
		}
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func isAllowedReadOnlySQL(raw string) bool {
	s := raw
	for {
		s = strings.TrimSpace(s)
		if strings.HasPrefix(s, "--") {
			if idx := strings.IndexByte(s, '\n'); idx >= 0 {
				s = s[idx+1:]
				continue
			}
			return false
		}
		if strings.HasPrefix(s, "/*") {
			if idx := strings.Index(s[2:], "*/"); idx >= 0 {
				s = s[2+idx+2:]
				continue
			}
			return false
		}
		break
	}
	if s == "" {
		return false
	}
	upper := strings.ToUpper(s)
	for _, kw := range []string{"SELECT", "WITH", "PRAGMA", "EXPLAIN"} {
		if upper == kw {
			return true
		}
		if strings.HasPrefix(upper, kw) {
			next := upper[len(kw)]
			if next == ' ' || next == '\t' || next == '\n' || next == '\r' || next == '(' || next == ';' {
				return true
			}
		}
	}
	return false
}

func (s *Server) handleFileSqliteTables(w http.ResponseWriter, r *http.Request) {
	qPath := strings.TrimSpace(r.URL.Query().Get("path"))
	if qPath == "" {
		s.writeError(w, http.StatusBadRequest, errors.New("path file database wajib diisi"))
		return
	}
	cleanPath, err := s.fileManagerPath(r, filepath.Clean(qPath))
	if err != nil {
		s.writeError(w, http.StatusForbidden, err)
		return
	}
	db, info, err := openReadOnlySQLite(cleanPath)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, os.ErrNotExist) {
			status = http.StatusNotFound
		}
		s.writeError(w, status, err)
		return
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	rows, err := db.QueryContext(ctx, `SELECT name, type, COALESCE(sql, '') FROM sqlite_master WHERE type IN ('table', 'view') AND name NOT LIKE 'sqlite_%' ORDER BY type, name`)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Errorf("gagal membaca daftar tabel: %w", err))
		return
	}
	defer rows.Close()

	tables := []sqliteTableInfo{}
	for rows.Next() {
		var t sqliteTableInfo
		if err := rows.Scan(&t.Name, &t.Type, &t.SQL); err != nil {
			continue
		}
		tables = append(tables, t)
	}
	if err := rows.Err(); err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}

	for i := range tables {
		var count int64
		countSQL := "SELECT COUNT(*) FROM " + quoteSQLiteIdent(tables[i].Name)
		if err := db.QueryRowContext(ctx, countSQL).Scan(&count); err != nil {
			tables[i].RowCount = -1
		} else {
			tables[i].RowCount = count
		}
	}

	s.writeJSON(w, http.StatusOK, sqliteTablesResponse{
		Path:      cleanPath,
		Name:      filepath.Base(cleanPath),
		SizeBytes: info.Size(),
		Tables:    tables,
	})
}

func (s *Server) handleFileSqliteTableRows(w http.ResponseWriter, r *http.Request) {
	qPath := strings.TrimSpace(r.URL.Query().Get("path"))
	tableName := strings.TrimSpace(r.URL.Query().Get("table"))
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if qPath == "" || tableName == "" {
		s.writeError(w, http.StatusBadRequest, errors.New("path file dan nama tabel wajib diisi"))
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	cleanPath, err := s.fileManagerPath(r, filepath.Clean(qPath))
	if err != nil {
		s.writeError(w, http.StatusForbidden, err)
		return
	}
	db, _, err := openReadOnlySQLite(cleanPath)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, os.ErrNotExist) {
			status = http.StatusNotFound
		}
		s.writeError(w, status, err)
		return
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var schemaSQL string
	err = db.QueryRowContext(ctx, `SELECT COALESCE(sql, '') FROM sqlite_master WHERE type IN ('table', 'view') AND name = ?`, tableName).Scan(&schemaSQL)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			s.writeError(w, http.StatusNotFound, errors.New("tabel tidak ditemukan"))
			return
		}
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}

	quotedTable := quoteSQLiteIdent(tableName)
	pragmaRows, err := db.QueryContext(ctx, "PRAGMA table_info("+quotedTable+")")
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Errorf("gagal membaca struktur kolom: %w", err))
		return
	}
	defer pragmaRows.Close()

	columns := []sqliteColumnInfo{}
	for pragmaRows.Next() {
		var cid int
		var name, colType string
		var notNull, pk int
		var dflt sql.NullString
		if err := pragmaRows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			continue
		}
		columns = append(columns, sqliteColumnInfo{
			Name:       name,
			Type:       colType,
			NotNull:    notNull != 0,
			PrimaryKey: pk != 0,
		})
	}
	if err := pragmaRows.Err(); err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}

	whereClause := ""
	var args []any
	if search != "" && len(columns) > 0 {
		parts := make([]string, 0, len(columns))
		pattern := "%" + search + "%"
		for _, col := range columns {
			parts = append(parts, "CAST("+quoteSQLiteIdent(col.Name)+" AS TEXT) LIKE ?")
			args = append(args, pattern)
		}
		whereClause = " WHERE " + strings.Join(parts, " OR ")
	}

	var total int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+quotedTable+whereClause, args...).Scan(&total); err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Errorf("gagal menghitung baris: %w", err))
		return
	}

	offset := (page - 1) * limit
	dataArgs := append(append([]any(nil), args...), limit, offset)
	dataSQL := "SELECT * FROM " + quotedTable + whereClause + " LIMIT ? OFFSET ?"
	dataRows, err := db.QueryContext(ctx, dataSQL, dataArgs...)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Errorf("gagal membaca data tabel: %w", err))
		return
	}
	defer dataRows.Close()

	outRows := [][]any{}
	colNames, err := dataRows.Columns()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	colCount := len(colNames)
	for dataRows.Next() {
		raw := make([]any, colCount)
		ptrs := make([]any, colCount)
		for i := range raw {
			ptrs[i] = &raw[i]
		}
		if err := dataRows.Scan(ptrs...); err != nil {
			continue
		}
		row := make([]any, colCount)
		for i, v := range raw {
			row[i] = formatSQLiteValue(v)
		}
		outRows = append(outRows, row)
	}
	if err := dataRows.Err(); err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}

	s.writeJSON(w, http.StatusOK, sqliteTableRowsResponse{
		Table:     tableName,
		SchemaSQL: schemaSQL,
		Columns:   columns,
		Rows:      outRows,
		Total:     total,
		Page:      page,
		Limit:     limit,
	})
}

func (s *Server) handleFileSqliteQuery(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var req struct {
		Path  string `json:"path"`
		SQL   string `json:"sql"`
		Limit int    `json:"limit"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, errors.New("payload JSON tidak valid"))
		return
	}
	qPath := strings.TrimSpace(req.Path)
	query := strings.TrimSpace(req.SQL)
	if qPath == "" || query == "" {
		s.writeError(w, http.StatusBadRequest, errors.New("path file dan query SQL wajib diisi"))
		return
	}
	if !isAllowedReadOnlySQL(query) {
		s.writeError(w, http.StatusBadRequest, errors.New("hanya query read-only (SELECT, WITH, PRAGMA, EXPLAIN) yang diizinkan di viewer ini"))
		return
	}
	limit := req.Limit
	if limit < 1 {
		limit = 200
	}
	if limit > 500 {
		limit = 500
	}

	cleanPath, err := s.fileManagerPath(r, filepath.Clean(qPath))
	if err != nil {
		s.writeError(w, http.StatusForbidden, err)
		return
	}
	db, _, err := openReadOnlySQLite(cleanPath)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, os.ErrNotExist) {
			status = http.StatusNotFound
		}
		s.writeError(w, status, err)
		return
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	started := time.Now()
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("query gagal: %w", err))
		return
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	outRows := [][]any{}
	truncated := false
	for rows.Next() {
		if len(outRows) >= limit {
			truncated = true
			break
		}
		raw := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range raw {
			ptrs[i] = &raw[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
		row := make([]any, len(cols))
		for i, v := range raw {
			row[i] = formatSQLiteValue(v)
		}
		outRows = append(outRows, row)
	}
	if err := rows.Err(); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}

	s.writeJSON(w, http.StatusOK, sqliteQueryResponse{
		Columns:    cols,
		Rows:       outRows,
		RowCount:   len(outRows),
		Truncated:  truncated,
		DurationMs: time.Since(started).Milliseconds(),
	})
}
