import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { DesktopIcon } from '@/components/desktop/DesktopIcon'
import { DesktopFolderIcon } from '@/components/desktop/DesktopFolderIcon'
import { DesktopFolderPopover } from '@/components/desktop/DesktopFolderPopover'
import { Button } from '@/components/ui/Button'
import { useI18n } from '@/lib/i18n'
import {
  cellSize,
  clampPoint,
  freeSlotNear,
  nearestSlot,
  slotOf,
  slotPoint,
  type IconPoint,
} from '@/lib/desktopIconLayout'
import { useDesktopIconStore, type DesktopFolder } from '@/store/desktopIconStore'
import { useThemeStore } from '@/store/themeStore'
import type { AppShortcut } from '@/types'

type DesktopEntry =
  | { kind: 'folder'; id: string; folder: DesktopFolder }
  | { kind: 'app'; id: string; app: AppShortcut }

interface DragState {
  id: string
  kind: 'folder' | 'app'
  /** where the pointer grabbed the icon, relative to its corner */
  grab: IconPoint
  point: IconPoint
}

function useViewport() {
  const [viewport, setViewport] = useState({ width: window.innerWidth, height: window.innerHeight })
  useEffect(() => {
    const onResize = () => setViewport({ width: window.innerWidth, height: window.innerHeight })
    window.addEventListener('resize', onResize)
    return () => window.removeEventListener('resize', onResize)
  }, [])
  return viewport
}

// The icons and folders of the desktop: on the grid in order (auto arrange) or where they were put.
// While arrange mode is on they can be dragged or dropped onto each other to form folders.
export function DesktopIconLayer({ apps }: { apps: AppShortcut[] }) {
  const { t } = useI18n()
  const size = useThemeStore((s) => s.desktopIconSize)
  const {
    show,
    autoArrange,
    alignToGrid,
    order,
    positions,
    folders,
    editing,
    openFolderId,
    setEditing,
    setOpenFolderId,
    reorder,
    place,
    createFolder,
    addAppToFolder,
  } = useDesktopIconStore()
  const viewport = useViewport()
  const [drag, setDrag] = useState<DragState | null>(null)
  const dragRef = useRef<DragState | null>(null)

  const appById = useMemo(() => new Map(apps.map((app) => [app.id, app])), [apps])

  const groupedAppIds = useMemo(() => {
    const set = new Set<string>()
    for (const folder of folders) {
      for (const appId of folder.appIds) set.add(appId)
    }
    return set
  }, [folders])

  // Top-level desktop entries: folders + ungrouped apps in saved order
  const ordered = useMemo<DesktopEntry[]>(() => {
    const allEntries = new Map<string, DesktopEntry>()
    for (const folder of folders) {
      allEntries.set(folder.id, { kind: 'folder', id: folder.id, folder })
    }
    for (const app of apps) {
      if (!groupedAppIds.has(app.id)) {
        allEntries.set(app.id, { kind: 'app', id: app.id, app })
      }
    }
    const known: DesktopEntry[] = []
    const used = new Set<string>()
    for (const id of order) {
      const entry = allEntries.get(id)
      if (entry && !used.has(id)) {
        known.push(entry)
        used.add(id)
      }
    }
    for (const entry of allEntries.values()) {
      if (!used.has(entry.id)) {
        known.push(entry)
      }
    }
    return known
  }, [apps, folders, groupedAppIds, order])

  const pointOf = useCallback(
    (entry: DesktopEntry, index: number): IconPoint => {
      if (autoArrange) return slotPoint(index, size, viewport.height)
      return positions[entry.id] ?? slotPoint(index, size, viewport.height)
    },
    [autoArrange, positions, size, viewport.height],
  )

  const cell = cellSize(size)

  const findDropTarget = useCallback(
    (current: DragState | null): DesktopEntry | null => {
      if (!current || current.kind !== 'app') return null
      const cx = current.point.x + cell.w / 2
      const cy = current.point.y + cell.h / 2
      const hitRadius = Math.min(cell.w, cell.h) * 0.42
      let best: DesktopEntry | null = null
      let bestDist = hitRadius
      ordered.forEach((entry, index) => {
        if (entry.id === current.id) return
        const pt = pointOf(entry, index)
        const dist = Math.hypot(cx - (pt.x + cell.w / 2), cy - (pt.y + cell.h / 2))
        if (dist < bestDist) {
          bestDist = dist
          best = entry
        }
      })
      return best
    },
    [cell.h, cell.w, ordered, pointOf],
  )

  // Esc ends the arrange mode
  useEffect(() => {
    if (!editing) return
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setEditing(false)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [editing, setEditing])

  // leaving the mode (or hiding the icons) drops a drag that was under way
  useEffect(() => {
    if (!editing) {
      dragRef.current = null
      setDrag(null)
    }
  }, [editing])

  const begin = (e: React.PointerEvent<HTMLDivElement>, entry: DesktopEntry, index: number) => {
    if (!editing || e.button !== 0) return
    e.currentTarget.setPointerCapture(e.pointerId)
    const at = pointOf(entry, index)
    const next: DragState = {
      id: entry.id,
      kind: entry.kind,
      grab: { x: e.clientX - at.x, y: e.clientY - at.y },
      point: at,
    }
    dragRef.current = next
    setDrag(next)
  }

  const move = (e: React.PointerEvent<HTMLDivElement>) => {
    const current = dragRef.current
    if (!current) return
    const next = { ...current, point: { x: e.clientX - current.grab.x, y: e.clientY - current.grab.y } }
    dragRef.current = next
    setDrag(next)
  }

  const end = () => {
    const current = dragRef.current
    dragRef.current = null
    setDrag(null)
    if (!current) return

    const mergeTarget = findDropTarget(current)
    if (mergeTarget && current.kind === 'app') {
      if (mergeTarget.kind === 'folder') {
        addAppToFolder(mergeTarget.id, current.id)
      } else {
        const folderId = createFolder(t('desktop.folder.defaultName'), [mergeTarget.id, current.id], mergeTarget.id)
        setOpenFolderId(folderId)
      }
      return
    }

    const wanted = nearestSlot(current.point, size, viewport)

    if (autoArrange) {
      // dropped on a slot: the item takes that place in the order and the rest close up around it
      const ids = ordered.map((entry) => entry.id).filter((id) => id !== current.id)
      ids.splice(Math.min(wanted.index, ids.length), 0, current.id)
      reorder(ids)
      return
    }

    if (alignToGrid) {
      // snapped to a slot; a slot somebody sits on gives way to the nearest free one
      const taken = new Set<number>()
      ordered.forEach((entry, i) => {
        if (entry.id !== current.id) taken.add(slotOf(pointOf(entry, i), size, viewport))
      })
      const slot = freeSlotNear(wanted.index, taken, size, viewport)
      place(current.id, slotPoint(slot, size, viewport.height))
      return
    }
    place(current.id, clampPoint(current.point, size, viewport))
  }

  const openFolder = useMemo(
    () => (openFolderId ? folders.find((f) => f.id === openFolderId) ?? null : null),
    [folders, openFolderId],
  )

  if (!show) return null

  const dropTarget = findDropTarget(drag)
  // where the dragged item would land, drawn as an outline when not merging into a folder
  const target =
    drag && !dropTarget && (autoArrange || alignToGrid)
      ? slotPoint(nearestSlot(drag.point, size, viewport).index, size, viewport.height)
      : null

  return (
    <>
      <div className="absolute inset-0 z-[10] select-none pointer-events-none">
        {target && drag ? (
          <div
            aria-hidden="true"
            className="absolute rounded-xl border-2 border-dashed"
            style={{
              left: target.x,
              top: target.y,
              width: cell.w - 8,
              height: cell.h - 8,
              borderColor: 'var(--win-border-focus)',
              background: 'var(--panel-primary-bg)',
            }}
          />
        ) : null}
        {ordered.map((entry, index) => {
          const dragging = drag?.id === entry.id
          const at = dragging && drag ? drag.point : pointOf(entry, index)
          const isDropActive = dropTarget?.id === entry.id
          return (
            <div
              key={entry.id}
              className="pointer-events-auto absolute"
              style={{
                left: at.x,
                top: at.y,
                zIndex: dragging ? 5 : undefined,
                opacity: dragging ? 0.85 : 1,
                touchAction: editing ? 'none' : undefined,
                transition: dragging || !editing ? 'none' : 'left 160ms ease, top 160ms ease',
              }}
              onPointerDown={(e) => begin(e, entry, index)}
              onPointerMove={move}
              onPointerUp={end}
              onPointerCancel={end}
            >
              {entry.kind === 'folder' ? (
                <DesktopFolderIcon
                  folder={entry.folder}
                  apps={entry.folder.appIds.map((id) => appById.get(id)).filter((a): a is AppShortcut => Boolean(a))}
                  editing={editing}
                  dropActive={isDropActive}
                  onOpen={() => setOpenFolderId(entry.id)}
                />
              ) : (
                <DesktopIcon app={entry.app} editing={editing} dropActive={isDropActive} />
              )}
            </div>
          )
        })}
      </div>

      {editing ? (
        <div className="pointer-events-none absolute left-1/2 top-14 z-[60] -translate-x-1/2" role="status">
          <div className="pointer-events-auto flex items-center gap-3 rounded-xl border border-[var(--menu-border)] bg-[var(--menu-bg)] px-3.5 py-2 text-[12px] text-[var(--win-text)] shadow-[var(--menu-shadow)] backdrop-blur-2xl">
            <span>{autoArrange ? t('desktop.view.editHintAuto') : t('desktop.view.editHintFree')}</span>
            <Button variant="primary" size="sm" onClick={() => setEditing(false)}>
              {t('desktop.view.done')}
            </Button>
          </div>
        </div>
      ) : null}

      {openFolder ? (
        <DesktopFolderPopover folder={openFolder} allApps={apps} onClose={() => setOpenFolderId(null)} />
      ) : null}
    </>
  )
}
