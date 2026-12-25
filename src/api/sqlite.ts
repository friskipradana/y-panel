import { agentApi } from './client'

export interface SqliteTableInfo {
  name: string
  type: 'table' | 'view' | string
  rowCount: number
  sql: string
}

export interface SqliteTablesResponse {
  path: string
  name: string
  sizeBytes: number
  tables: SqliteTableInfo[]
}

export interface SqliteColumnInfo {
  name: string
  type: string
  notNull: boolean
  primaryKey: boolean
}

export interface SqliteTableRowsResponse {
  table: string
  schemaSql: string
  columns: SqliteColumnInfo[]
  rows: (string | number | boolean | null)[][]
  total: number
  page: number
  limit: number
}

export interface SqliteQueryResponse {
  columns: string[]
  rows: (string | number | boolean | null)[][]
  rowCount: number
  truncated: boolean
  durationMs: number
}

export const listSqliteTables = (path: string) =>
  agentApi
    .get<SqliteTablesResponse>('/api/v1/files/sqlite/tables', { params: { path } })
    .then((r) => r.data)

export const getSqliteTableRows = (
  path: string,
  table: string,
  opts?: { page?: number; limit?: number; search?: string },
) =>
  agentApi
    .get<SqliteTableRowsResponse>('/api/v1/files/sqlite/table', {
      params: {
        path,
        table,
        page: opts?.page ?? 1,
        limit: opts?.limit ?? 50,
        ...(opts?.search ? { search: opts.search } : {}),
      },
    })
    .then((r) => r.data)

export const runSqliteQuery = (path: string, sql: string, limit = 200) =>
  agentApi
    .post<SqliteQueryResponse>('/api/v1/files/sqlite/query', { path, sql, limit })
    .then((r) => r.data)
