import { useEffect, useMemo, useState } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Database, Play, RefreshCcw, Search, Table2, Code2, FileCode2 } from 'lucide-react'
import { toast } from 'sonner'
import { copyTextToClipboard } from '@/api/agent'
import { getSqliteTableRows, listSqliteTables, runSqliteQuery, type SqliteQueryResponse } from '@/api/sqlite'
import { Button } from '@/components/ui/Button'
import { TextInput } from '@/components/ui/Field'
import { IconButton } from '@/components/ui/IconButton'
import { EmptyState, ErrorState, LoadingState } from '@/components/ui/states'
import { formatSize } from '@/components/windows/file-manager/fileManagerConfig'
import { useI18n } from '@/lib/i18n'
import type { WindowState } from '@/types'

type ViewerTab = 'data' | 'schema' | 'sql'

function errorMessage(err: unknown, fallback: string) {
  const ax = err as { response?: { data?: { error?: string } }; message?: string }
  return ax?.response?.data?.error || ax?.message || fallback
}

export function SqliteViewerWindow({ win, authenticated }: { win?: WindowState; authenticated?: boolean }) {
  const { t } = useI18n()
  const paramPath = typeof win?.params?.path === 'string' ? win.params.path : ''
  const paramName = typeof win?.params?.name === 'string' ? win.params.name : ''
  const openRequest = win?.params?.openRequest

  const [filePath, setFilePath] = useState(paramPath)
  const [fileName, setFileName] = useState(paramName)
  const [activeTab, setActiveTab] = useState<ViewerTab>('data')
  const [tableFilter, setTableFilter] = useState('')
  const [selectedTable, setSelectedTable] = useState<string>('')
  const [searchInput, setSearchInput] = useState('')
  const [searchQuery, setSearchQuery] = useState('')
  const [page, setPage] = useState(1)
  const [sqlText, setSqlText] = useState('')
  const [queryResult, setQueryResult] = useState<SqliteQueryResponse | null>(null)
  const [queryError, setQueryError] = useState<string | null>(null)

  useEffect(() => {
    if (!paramPath) return
    setFilePath(paramPath)
    setFileName(paramName || paramPath.split('/').pop() || paramPath)
    setSelectedTable('')
    setTableFilter('')
    setSearchInput('')
    setSearchQuery('')
    setPage(1)
    setActiveTab('data')
    setQueryResult(null)
    setQueryError(null)
  }, [paramPath, paramName, openRequest])

  const tablesQuery = useQuery({
    queryKey: ['sqlite-tables', filePath],
    queryFn: () => listSqliteTables(filePath),
    enabled: Boolean(authenticated && filePath),
    retry: false,
  })

  const tables = useMemo(() => tablesQuery.data?.tables ?? [], [tablesQuery.data?.tables])

  useEffect(() => {
    if (tables.length === 0) return
    if (!selectedTable || !tables.some((tb) => tb.name === selectedTable)) {
      const first = tables[0].name
      setSelectedTable(first)
      setSqlText(`SELECT * FROM "${first.replace(/"/g, '""')}" LIMIT 50;`)
      setPage(1)
    }
  }, [tables, selectedTable])

  const filteredTables = useMemo(() => {
    const q = tableFilter.trim().toLowerCase()
    if (!q) return tables
    return tables.filter((tb) => tb.name.toLowerCase().includes(q))
  }, [tables, tableFilter])

  const rowsQuery = useQuery({
    queryKey: ['sqlite-table-rows', filePath, selectedTable, page, searchQuery],
    queryFn: () => getSqliteTableRows(filePath, selectedTable, { page, limit: 50, search: searchQuery }),
    enabled: Boolean(authenticated && filePath && selectedTable && activeTab !== 'sql'),
    retry: false,
  })

  const queryMut = useMutation({
    mutationFn: (sql: string) => runSqliteQuery(filePath, sql, 200),
    onSuccess: (data) => {
      setQueryError(null)
      setQueryResult(data)
    },
    onError: (err) => {
      setQueryResult(null)
      setQueryError(errorMessage(err, t('sqliteViewer.queryError')))
    },
  })

  const handleCopyCell = async (value: string | number | boolean | null) => {
    if (value === null || value === undefined) return
    try {
      await copyTextToClipboard(String(value))
      toast.success(t('sqliteViewer.copiedCell'))
    } catch {
      // ignore clipboard errors
    }
  }

  const handleSelectTable = (name: string) => {
    setSelectedTable(name)
    setPage(1)
    setSearchInput('')
    setSearchQuery('')
    if (!sqlText.trim()) {
      setSqlText(`SELECT * FROM "${name.replace(/"/g, '""')}" LIMIT 50;`)
    }
  }

  const handleRunSql = () => {
    const trimmed = sqlText.trim()
    if (!trimmed || !filePath) return
    queryMut.mutate(trimmed)
  }

  const totalRows = rowsQuery.data?.total ?? 0
  const limit = rowsQuery.data?.limit ?? 50
  const totalPages = Math.max(1, Math.ceil(totalRows / limit))

  if (!filePath) {
    return (
      <div className="sv-root">
        <EmptyState icon={<Database />}>
          {t('sqliteViewer.noFile')}
        </EmptyState>
      </div>
    )
  }

  return (
    <div className="sv-root">
      <div className="sv-header">
        <div className="sv-header__info">
          <Database size={16} strokeWidth={1.75} className="shrink-0" />
          <span className="sv-header__title">{tablesQuery.data?.name || fileName}</span>
          <span className="sv-header__path" title={filePath}>{filePath}</span>
          {tablesQuery.data ? (
            <span className="sv-header__meta">{formatSize(tablesQuery.data.sizeBytes)}</span>
          ) : null}
        </div>
        <div className="sv-header__actions">
          <span className="sv-badge">{t('sqliteViewer.readOnly')}</span>
          <IconButton
            label={t('common.refresh')}
            onClick={() => {
              void tablesQuery.refetch()
              if (selectedTable) void rowsQuery.refetch()
            }}
          >
            <RefreshCcw className={`h-3.5 w-3.5${tablesQuery.isFetching || rowsQuery.isFetching ? ' animate-spin' : ''}`} />
          </IconButton>
        </div>
      </div>

      {tablesQuery.isLoading ? (
        <LoadingState>{t('common.loading')}</LoadingState>
      ) : tablesQuery.isError ? (
        <ErrorState
          title={t('sqliteViewer.loadError')}
          hint={errorMessage(tablesQuery.error, t('sqliteViewer.loadError'))}
          action={
            <Button size="sm" variant="ghost" onClick={() => void tablesQuery.refetch()}>
              {t('common.retry')}
            </Button>
          }
        />
      ) : tables.length === 0 ? (
        <EmptyState icon={<Table2 />}>{t('sqliteViewer.emptyTables')}</EmptyState>
      ) : (
        <div className="sv-body">
          <aside className="sv-sidebar">
            <div className="sv-sidebar__top">
              <div className="sv-sidebar__label">
                <span>{t('sqliteViewer.tables')}</span>
                <span className="panel-mono">{tables.length}</span>
              </div>
              <TextInput
                placeholder={t('sqliteViewer.filterTables')}
                value={tableFilter}
                onChange={(e) => setTableFilter(e.target.value)}
              />
            </div>
            <div className="sv-sidebar__list">
              {filteredTables.map((tb) => (
                <button
                  key={tb.name}
                  type="button"
                  className={`sv-table-item${tb.name === selectedTable ? ' sv-table-item--active' : ''}`}
                  onClick={() => handleSelectTable(tb.name)}
                  title={tb.name}
                >
                  <span className="sv-table-item__name">
                    <Table2 size={13} strokeWidth={1.75} className="shrink-0" />
                    <span className="sv-table-item__text">{tb.name}</span>
                  </span>
                  <span className="sv-table-item__count">{tb.rowCount >= 0 ? tb.rowCount : '?'}</span>
                </button>
              ))}
            </div>
          </aside>

          <section className="sv-main">
            <div className="sv-toolbar">
              <div className="sv-tabs" role="tablist">
                <button
                  type="button"
                  role="tab"
                  aria-selected={activeTab === 'data'}
                  className={`sv-tab${activeTab === 'data' ? ' sv-tab--active' : ''}`}
                  onClick={() => setActiveTab('data')}
                >
                  <Table2 size={13} strokeWidth={1.75} />
                  <span>{t('sqliteViewer.tabData')}</span>
                </button>
                <button
                  type="button"
                  role="tab"
                  aria-selected={activeTab === 'schema'}
                  className={`sv-tab${activeTab === 'schema' ? ' sv-tab--active' : ''}`}
                  onClick={() => setActiveTab('schema')}
                >
                  <FileCode2 size={13} strokeWidth={1.75} />
                  <span>{t('sqliteViewer.tabSchema')}</span>
                </button>
                <button
                  type="button"
                  role="tab"
                  aria-selected={activeTab === 'sql'}
                  className={`sv-tab${activeTab === 'sql' ? ' sv-tab--active' : ''}`}
                  onClick={() => setActiveTab('sql')}
                >
                  <Code2 size={13} strokeWidth={1.75} />
                  <span>{t('sqliteViewer.tabSql')}</span>
                </button>
              </div>

              {activeTab === 'data' ? (
                <form
                  className="flex items-center gap-1.5"
                  onSubmit={(e) => {
                    e.preventDefault()
                    setPage(1)
                    setSearchQuery(searchInput.trim())
                  }}
                >
                  <TextInput
                    placeholder={t('sqliteViewer.searchPlaceholder')}
                    value={searchInput}
                    onChange={(e) => setSearchInput(e.target.value)}
                  />
                  <IconButton type="submit" label={t('common.search')}>
                    <Search className="h-3.5 w-3.5" />
                  </IconButton>
                </form>
              ) : null}
            </div>

            {activeTab === 'data' ? (
              !selectedTable ? (
                <EmptyState icon={<Table2 />}>{t('sqliteViewer.selectTable')}</EmptyState>
              ) : rowsQuery.isLoading ? (
                <LoadingState>{t('common.loading')}</LoadingState>
              ) : rowsQuery.isError ? (
                <ErrorState
                  title={t('sqliteViewer.loadError')}
                  hint={errorMessage(rowsQuery.error, t('sqliteViewer.loadError'))}
                  action={
                    <Button size="sm" variant="ghost" onClick={() => void rowsQuery.refetch()}>
                      {t('common.retry')}
                    </Button>
                  }
                />
              ) : (rowsQuery.data?.rows.length ?? 0) === 0 ? (
                <EmptyState icon={<Table2 />}>{t('sqliteViewer.emptyRows')}</EmptyState>
              ) : (
                <>
                  <div className="sv-grid-wrap">
                    <table className="sv-table">
                      <thead>
                        <tr>
                          {rowsQuery.data?.columns.map((col) => (
                            <th key={col.name} title={col.type || undefined}>
                              {col.name}
                              {col.primaryKey ? <span className="sv-pk-badge">PK</span> : null}
                            </th>
                          ))}
                        </tr>
                      </thead>
                      <tbody>
                        {rowsQuery.data?.rows.map((row, rIdx) => (
                          <tr key={rIdx}>
                            {row.map((val, cIdx) => (
                              <td
                                key={cIdx}
                                className={val === null ? 'sv-cell--null' : 'sv-cell--clickable'}
                                title={val === null ? 'NULL' : String(val)}
                                onClick={() => void handleCopyCell(val)}
                              >
                                {val === null ? 'NULL' : String(val)}
                              </td>
                            ))}
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                  <div className="sv-footer">
                    <span className="panel-mono">{t('sqliteViewer.rowsCount', { count: totalRows })}</span>
                    <div className="sv-footer__pager">
                      <Button size="sm" variant="ghost" disabled={page <= 1} onClick={() => setPage((p) => Math.max(1, p - 1))}>
                        {t('sqliteViewer.prev')}
                      </Button>
                      <span className="panel-mono">{t('sqliteViewer.pageInfo', { page, total: totalPages })}</span>
                      <Button size="sm" variant="ghost" disabled={page >= totalPages} onClick={() => setPage((p) => Math.min(totalPages, p + 1))}>
                        {t('sqliteViewer.next')}
                      </Button>
                    </div>
                  </div>
                </>
              )
            ) : activeTab === 'schema' ? (
              !selectedTable ? (
                <EmptyState icon={<FileCode2 />}>{t('sqliteViewer.selectTable')}</EmptyState>
              ) : rowsQuery.isLoading ? (
                <LoadingState>{t('common.loading')}</LoadingState>
              ) : rowsQuery.isError ? (
                <ErrorState
                  title={t('sqliteViewer.loadError')}
                  hint={errorMessage(rowsQuery.error, t('sqliteViewer.loadError'))}
                  action={
                    <Button size="sm" variant="ghost" onClick={() => void rowsQuery.refetch()}>
                      {t('common.retry')}
                    </Button>
                  }
                />
              ) : (
                <div className="sv-grid-wrap">
                  <div className="sv-schema-wrap">
                    <table className="sv-table">
                      <thead>
                        <tr>
                          <th>{t('sqliteViewer.colName')}</th>
                          <th>{t('sqliteViewer.colType')}</th>
                          <th>{t('sqliteViewer.colNotNull')}</th>
                          <th>{t('sqliteViewer.colPk')}</th>
                        </tr>
                      </thead>
                      <tbody>
                        {rowsQuery.data?.columns.map((col) => (
                          <tr key={col.name}>
                            <td>{col.name}</td>
                            <td>{col.type || '-'}</td>
                            <td>{col.notNull ? t('sqliteViewer.yes') : t('sqliteViewer.no')}</td>
                            <td>{col.primaryKey ? t('sqliteViewer.yes') : t('sqliteViewer.no')}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                    {rowsQuery.data?.schemaSql ? (
                      <div>
                        <div className="sv-sidebar__label">{t('sqliteViewer.ddlTitle')}</div>
                        <pre className="sv-ddl">{rowsQuery.data.schemaSql}</pre>
                      </div>
                    ) : null}
                  </div>
                </div>
              )
            ) : (
              <>
                <div className="sv-sql-box">
                  <textarea
                    className="sv-sql-input"
                    value={sqlText}
                    onChange={(e) => setSqlText(e.target.value)}
                    placeholder={t('sqliteViewer.queryPlaceholder')}
                    onKeyDown={(e) => {
                      if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
                        e.preventDefault()
                        handleRunSql()
                      }
                    }}
                  />
                  <div className="sv-sql-actions">
                    <span className="sv-sql-hint">{t('sqliteViewer.runHint')}</span>
                    <Button
                      variant="primary"
                      size="sm"
                      loading={queryMut.isPending}
                      disabled={!sqlText.trim()}
                      onClick={handleRunSql}
                    >
                      <Play size={13} strokeWidth={1.75} />
                      <span>{t('sqliteViewer.runQuery')}</span>
                    </Button>
                  </div>
                </div>

                {queryError ? (
                  <ErrorState title={t('sqliteViewer.queryError')} hint={queryError} />
                ) : queryResult ? (
                  <>
                    <div className="sv-grid-wrap">
                      {queryResult.rows.length === 0 ? (
                        <EmptyState icon={<Table2 />}>{t('sqliteViewer.emptyRows')}</EmptyState>
                      ) : (
                        <table className="sv-table">
                          <thead>
                            <tr>
                              {queryResult.columns.map((col) => (
                                <th key={col}>{col}</th>
                              ))}
                            </tr>
                          </thead>
                          <tbody>
                            {queryResult.rows.map((row, rIdx) => (
                              <tr key={rIdx}>
                                {row.map((val, cIdx) => (
                                  <td
                                    key={cIdx}
                                    className={val === null ? 'sv-cell--null' : 'sv-cell--clickable'}
                                    title={val === null ? 'NULL' : String(val)}
                                    onClick={() => void handleCopyCell(val)}
                                  >
                                    {val === null ? 'NULL' : String(val)}
                                  </td>
                                ))}
                              </tr>
                            ))}
                          </tbody>
                        </table>
                      )}
                    </div>
                    <div className="sv-footer">
                      <span className="panel-mono">
                        {t('sqliteViewer.rowsCount', { count: queryResult.rowCount })}
                        {' · '}
                        {t('sqliteViewer.duration', { ms: queryResult.durationMs })}
                      </span>
                      {queryResult.truncated ? (
                        <span>{t('sqliteViewer.truncated', { count: queryResult.rowCount })}</span>
                      ) : null}
                    </div>
                  </>
                ) : (
                  <EmptyState icon={<Code2 />}>{t('sqliteViewer.runHint')}</EmptyState>
                )}
              </>
            )}
          </section>
        </div>
      )}
    </div>
  )
}
