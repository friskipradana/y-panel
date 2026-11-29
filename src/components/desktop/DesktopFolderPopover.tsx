import { useEffect, useMemo, useRef, useState } from 'react'
import { Check, FolderOpen, Pencil, Plus, Trash2, X } from 'lucide-react'
import { toast } from 'sonner'
import type { AppShortcut } from '@/types'
import { useDesktopIconStore, type DesktopFolder } from '@/store/desktopIconStore'
import { useWindowStore } from '@/store/windowStore'
import { AppIcon } from '@/components/common/AppIcon'
import { IconBadge } from '@/components/ui/IconBadge'
import { IconButton } from '@/components/ui/IconButton'
import { useI18n, windowTitleKey } from '@/lib/i18n'
import { Z } from '@/lib/zLayers'

interface Props {
  folder: DesktopFolder
  allApps: AppShortcut[]
  onClose: () => void
}

export function DesktopFolderPopover({ folder, allApps, onClose }: Props) {
  const { t } = useI18n()
  const openWindow = useWindowStore((s) => s.openWindow)
  const { folders, renameFolder, deleteFolder, addAppToFolder, removeAppFromFolder } = useDesktopIconStore()

  const [renaming, setRenaming] = useState(false)
  const [draftName, setDraftName] = useState(folder.name)
  const [pickerOpen, setPickerOpen] = useState(false)
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    setDraftName(folder.name)
  }, [folder.name])

  useEffect(() => {
    if (renaming) {
      inputRef.current?.focus()
      inputRef.current?.select()
    }
  }, [renaming])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        if (renaming) {
          setRenaming(false)
          setDraftName(folder.name)
        } else if (pickerOpen) {
          setPickerOpen(false)
        } else {
          onClose()
        }
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [folder.name, onClose, pickerOpen, renaming])

  const appById = useMemo(() => new Map(allApps.map((a) => [a.id, a])), [allApps])
  const folderApps = useMemo(
    () => folder.appIds.map((id) => appById.get(id)).filter((a): a is AppShortcut => Boolean(a)),
    [appById, folder.appIds],
  )

  const groupedElsewhere = useMemo(() => {
    const set = new Set<string>()
    for (const f of folders) {
      for (const id of f.appIds) set.add(id)
    }
    return set
  }, [folders])

  const addableApps = useMemo(
    () => allApps.filter((a) => !folder.appIds.includes(a.id)),
    [allApps, folder.appIds],
  )

  const labelOf = (app: AppShortcut) => {
    if (app.windowId === 'installed-app') return app.label
    if (app.windowId) {
      const key = `desktop.app.${app.windowId}`
      const loc = t(key)
      if (loc && loc !== key) return loc
      const wKey = windowTitleKey(app.windowId)
      const wLoc = t(wKey)
      if (wLoc && wLoc !== wKey) return wLoc
    }
    return app.label
  }

  const commitRename = () => {
    const clean = draftName.trim()
    if (clean && clean !== folder.name) {
      renameFolder(folder.id, clean)
    } else {
      setDraftName(folder.name)
    }
    setRenaming(false)
  }

  const launchApp = (app: AppShortcut) => {
    if (app.url) {
      window.open(app.url, '_blank')
    } else if (app.windowId) {
      openWindow(app.windowId, app.params)
    }
    onClose()
  }

  const handleDissolve = () => {
    deleteFolder(folder.id)
    toast.success(t('desktop.folder.dissolved'))
    onClose()
  }

  return (
    <div
      className="fixed inset-0 flex items-center justify-center bg-black/25 backdrop-blur-[2px] p-4"
      style={{ zIndex: Z.desktopContextMenu }}
      role="dialog"
      aria-modal="true"
      aria-label={folder.name}
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) onClose()
      }}
    >
      <div className="flex w-full max-w-[440px] flex-col overflow-hidden rounded-2xl border border-[var(--menu-border)] bg-[var(--menu-bg)] text-[var(--win-text)] shadow-[var(--menu-shadow)] backdrop-blur-2xl">
        {/* Header */}
        <div className="flex items-center gap-2 border-b border-[var(--win-border)] px-4 py-3">
          <FolderOpen size={16} strokeWidth={1.75} className="shrink-0 text-[var(--panel-primary-text)]" />
          {renaming ? (
            <form
              className="flex flex-1 items-center gap-1.5"
              onSubmit={(e) => {
                e.preventDefault()
                commitRename()
              }}
            >
              <input
                ref={inputRef}
                type="text"
                value={draftName}
                onChange={(e) => setDraftName(e.target.value)}
                onBlur={commitRename}
                placeholder={t('desktop.folder.renamePlaceholder')}
                maxLength={40}
                className="panel-input h-7 flex-1 px-2 text-[13px] font-semibold"
              />
              <IconButton type="submit" size="sm" tone="primary" label={t('common.save')}>
                <Check size={14} strokeWidth={2} />
              </IconButton>
            </form>
          ) : (
            <button
              type="button"
              onClick={() => setRenaming(true)}
              title={t('desktop.folder.rename')}
              className="group flex min-w-0 flex-1 items-center gap-1.5 rounded-md px-1 py-0.5 text-left hover:bg-[var(--panel-surface-hover)] cursor-pointer"
            >
              <span className="truncate text-[13.5px] font-semibold text-[var(--win-text)]">{folder.name}</span>
              <Pencil size={12} strokeWidth={1.75} className="shrink-0 text-[var(--text-secondary)] opacity-60 group-hover:opacity-100" />
            </button>
          )}

          <span className="shrink-0 rounded-full bg-[var(--panel-surface-strong)] px-2 py-0.5 text-[10.5px] font-medium text-[var(--text-secondary)]">
            {t('desktop.folder.count', { count: folderApps.length })}
          </span>

          <IconButton
            size="sm"
            variant="outline"
            tone={pickerOpen ? 'primary' : 'default'}
            label={t('desktop.folder.addApp')}
            aria-expanded={pickerOpen}
            onClick={() => setPickerOpen((v) => !v)}
          >
            <Plus size={14} strokeWidth={1.75} />
          </IconButton>

          <IconButton
            size="sm"
            tone="danger"
            label={t('desktop.folder.dissolve')}
            title={`${t('desktop.folder.dissolve')} (${t('desktop.folder.dissolveHint')})`}
            onClick={handleDissolve}
          >
            <Trash2 size={14} strokeWidth={1.75} />
          </IconButton>

          <IconButton size="sm" label={t('common.close')} onClick={onClose}>
            <X size={15} strokeWidth={1.75} />
          </IconButton>
        </div>

        {/* Quick-add app picker */}
        {pickerOpen ? (
          <div className="border-b border-[var(--win-border)] bg-[var(--panel-surface)] px-3.5 py-2.5">
            <div className="mb-1.5 text-[11px] font-semibold text-[var(--text-secondary)]">
              {t('desktop.folder.addApp')}
            </div>
            {addableApps.length === 0 ? (
              <p className="text-[11.5px] text-[var(--text-secondary)]">{t('desktop.folder.addAppEmpty')}</p>
            ) : (
              <div className="flex max-h-36 flex-wrap gap-1.5 overflow-y-auto">
                {addableApps.map((app) => (
                  <button
                    key={app.id}
                    type="button"
                    onClick={() => addAppToFolder(folder.id, app.id)}
                    className="inline-flex items-center gap-1.5 rounded-lg border border-[var(--win-border)] bg-[var(--win-content-bg)] px-2 py-1 text-[11.5px] font-medium text-[var(--win-text)] hover:border-[var(--panel-primary-solid)] hover:bg-[var(--panel-primary-bg)] transition cursor-pointer"
                  >
                    <AppIcon kind={app.windowId || app.id} iconKey={app.iconKey} iconColor={app.iconColor} size={14} />
                    <span className="max-w-[120px] truncate">{labelOf(app)}</span>
                    {groupedElsewhere.has(app.id) ? (
                      <span className="h-1.5 w-1.5 rounded-full bg-[var(--panel-warning-text)]" aria-hidden="true" />
                    ) : null}
                  </button>
                ))}
              </div>
            )}
          </div>
        ) : null}

        {/* Apps inside folder */}
        <div className="max-h-[55vh] overflow-y-auto p-4">
          {folderApps.length === 0 ? (
            <div className="flex flex-col items-center justify-center gap-2.5 py-6 text-center">
              <p className="max-w-[280px] text-[12px] text-[var(--text-secondary)]">{t('desktop.folder.empty')}</p>
              <button
                type="button"
                onClick={() => setPickerOpen(true)}
                className="panel-btn panel-btn--primary text-[12px]"
              >
                <Plus size={13} strokeWidth={2} />
                {t('desktop.folder.addApp')}
              </button>
            </div>
          ) : (
            <div className="grid grid-cols-3 gap-2 sm:grid-cols-4">
              {folderApps.map((app) => {
                const label = labelOf(app)
                return (
                  <div key={app.id} className="group relative flex flex-col items-center">
                    <button
                      type="button"
                      onClick={() => launchApp(app)}
                      title={label}
                      className="flex w-full flex-col items-center gap-1.5 rounded-xl p-2 hover:bg-[var(--panel-surface-hover)] focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--panel-primary-solid)] transition cursor-pointer"
                    >
                      <IconBadge size="lg" className="h-11 w-11 rounded-xl bg-[var(--win-content-bg)] shadow-xs">
                        <AppIcon kind={app.windowId || app.id} iconKey={app.iconKey} iconColor={app.iconColor} size={24} />
                      </IconBadge>
                      <span className="line-clamp-2 w-full text-center text-[11px] font-medium leading-tight text-[var(--win-text)]">
                        {label}
                      </span>
                    </button>
                    <IconButton
                      size="sm"
                      tone="danger"
                      variant="outline"
                      label={`${t('desktop.folder.removeApp')}: ${label}`}
                      title={t('desktop.folder.removeApp')}
                      className="absolute right-1 top-1 !h-5 !w-5 rounded-full opacity-0 transition group-hover:opacity-100 focus-visible:opacity-100"
                      onClick={(e) => {
                        e.stopPropagation()
                        removeAppFromFolder(folder.id, app.id)
                      }}
                    >
                      <X size={11} strokeWidth={2} />
                    </IconButton>
                  </div>
                )
              })}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
