import { create } from 'zustand'
import type { IconPoint } from '@/lib/desktopIconLayout'
import type { DesktopIconSize } from '@/store/themeStore'

// How the icons of the desktop are laid out. Kept in this browser, like the theme.

export type IconSort = 'name' | 'type' | 'default'

export interface DesktopFolder {
  id: string
  name: string
  appIds: string[]
}

const STORAGE_KEY = 'reneo-desktop-icons'

interface Stored {
  show: boolean
  autoArrange: boolean
  alignToGrid: boolean
  // widgets go exactly where they are dropped: anywhere on the screen, over each other if need be
  freeWidgets: boolean
  order: string[]
  positions: Record<string, IconPoint>
  folders: DesktopFolder[]
  // the phone home: size of the tiles and order of the apps, apart from the desktop
  mobileSize: DesktopIconSize
  mobileOrder: string[]
}

const DEFAULTS: Stored = {
  show: true,
  autoArrange: true,
  alignToGrid: false,
  freeWidgets: true,
  order: [],
  positions: {},
  folders: [],
  mobileSize: 'medium',
  mobileOrder: [],
}

function sanitizeFolders(raw: unknown): DesktopFolder[] {
  if (!Array.isArray(raw)) return []
  const seenFolders = new Set<string>()
  const seenApps = new Set<string>()
  const out: DesktopFolder[] = []
  for (const item of raw) {
    if (!item || typeof item !== 'object') continue
    const rec = item as Partial<DesktopFolder>
    const id = typeof rec.id === 'string' && rec.id.trim() ? rec.id.trim() : ''
    if (!id || seenFolders.has(id)) continue
    seenFolders.add(id)
    const name = typeof rec.name === 'string' && rec.name.trim() ? rec.name.trim() : 'Folder'
    const appIds: string[] = []
    if (Array.isArray(rec.appIds)) {
      for (const appId of rec.appIds) {
        if (typeof appId === 'string' && appId.trim() && !seenApps.has(appId)) {
          seenApps.add(appId)
          appIds.push(appId)
        }
      }
    }
    out.push({ id, name, appIds })
  }
  return out
}

function load(): Stored {
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY)
    if (!raw) return DEFAULTS
    const parsed = JSON.parse(raw) as Partial<Stored>
    return {
      show: parsed.show ?? DEFAULTS.show,
      autoArrange: parsed.autoArrange ?? DEFAULTS.autoArrange,
      alignToGrid: parsed.alignToGrid ?? DEFAULTS.alignToGrid,
      freeWidgets: parsed.freeWidgets ?? DEFAULTS.freeWidgets,
      order: Array.isArray(parsed.order) ? parsed.order.filter((id) => typeof id === 'string') : [],
      positions: parsed.positions && typeof parsed.positions === 'object' ? parsed.positions : {},
      folders: sanitizeFolders(parsed.folders),
      mobileSize: parsed.mobileSize === 'large' || parsed.mobileSize === 'small' ? parsed.mobileSize : 'medium',
      mobileOrder: Array.isArray(parsed.mobileOrder) ? parsed.mobileOrder.filter((id) => typeof id === 'string') : [],
    }
  } catch {
    return DEFAULTS
  }
}

function save(next: Stored) {
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(next))
  } catch {
    // storage unavailable: the layout lasts until the page is closed
  }
}

interface DesktopIconState extends Stored {
  // the mode in which icons can be dragged; not kept
  editing: boolean
  /** Currently opened desktop folder popover id; not persisted */
  openFolderId: string | null
  setShow: (show: boolean) => void
  setAutoArrange: (autoArrange: boolean) => void
  setAlignToGrid: (alignToGrid: boolean) => void
  setFreeWidgets: (freeWidgets: boolean) => void
  setEditing: (editing: boolean) => void
  setOpenFolderId: (id: string | null) => void
  /** Applies an order (and drops free positions: the grid arranges the icons again) */
  sort: (order: string[]) => void
  /** Moves one icon to a place in the order (auto arrange) */
  reorder: (order: string[]) => void
  place: (id: string, point: IconPoint) => void
  createFolder: (name: string, appIds?: string[], replaceId?: string) => string
  renameFolder: (folderId: string, name: string) => void
  deleteFolder: (folderId: string) => void
  addAppToFolder: (folderId: string, appId: string) => void
  removeAppFromFolder: (folderId: string, appId: string) => void
  hydrateFolders: (folders: DesktopFolder[]) => void
  /** The desktop back to its defaults; the phone is not touched */
  reset: () => void
  setMobileSize: (size: DesktopIconSize) => void
  setMobileOrder: (order: string[]) => void
  resetMobile: () => void
}

export const useDesktopIconStore = create<DesktopIconState>((set, get) => {
  const commit = (patch: Partial<Stored>) => {
    const { show, autoArrange, alignToGrid, freeWidgets, order, positions, folders, mobileSize, mobileOrder } = get()
    const next: Stored = {
      show,
      autoArrange,
      alignToGrid,
      freeWidgets,
      order,
      positions,
      folders,
      mobileSize,
      mobileOrder,
      ...patch,
    }
    save(next)
    set(patch)
  }
  return {
    ...load(),
    editing: false,
    openFolderId: null,
    setShow: (show) => commit({ show }),
    setAutoArrange: (autoArrange) => commit({ autoArrange }),
    setAlignToGrid: (alignToGrid) => commit({ alignToGrid }),
    setFreeWidgets: (freeWidgets) => commit({ freeWidgets }),
    setEditing: (editing) => set({ editing }),
    setOpenFolderId: (openFolderId) => set({ openFolderId }),
    sort: (order) => commit({ order, positions: {} }),
    reorder: (order) => commit({ order }),
    place: (id, point) => commit({ positions: { ...get().positions, [id]: point } }),
    createFolder: (name, appIds = [], replaceId) => {
      const id = `folder-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 6)}`
      const cleanName = name.trim() || 'Folder'
      const uniqueAppIds = [...new Set(appIds.filter((a) => typeof a === 'string' && a.trim()))]
      const moveSet = new Set(uniqueAppIds)
      const prev = get()
      const cleanedFolders = prev.folders.map((f) => ({
        ...f,
        appIds: f.appIds.filter((a) => !moveSet.has(a)),
      }))
      const nextFolders = [...cleanedFolders, { id, name: cleanName, appIds: uniqueAppIds }]
      const nextOrder = prev.order.filter((item) => !moveSet.has(item))
      if (replaceId) {
        const idx = prev.order.indexOf(replaceId)
        if (idx >= 0) {
          nextOrder.splice(Math.min(idx, nextOrder.length), 0, id)
        } else {
          nextOrder.unshift(id)
        }
      } else {
        nextOrder.unshift(id)
      }
      const nextPositions = { ...prev.positions }
      if (replaceId && prev.positions[replaceId]) {
        nextPositions[id] = prev.positions[replaceId]
      }
      for (const appId of uniqueAppIds) {
        delete nextPositions[appId]
      }
      commit({ folders: nextFolders, order: nextOrder, positions: nextPositions })
      return id
    },
    renameFolder: (folderId, name) => {
      const clean = name.trim()
      if (!clean) return
      const nextFolders = get().folders.map((f) => (f.id === folderId ? { ...f, name: clean } : f))
      commit({ folders: nextFolders })
    },
    deleteFolder: (folderId) => {
      const prev = get()
      const target = prev.folders.find((f) => f.id === folderId)
      if (!target) return
      const nextFolders = prev.folders.filter((f) => f.id !== folderId)
      const idx = prev.order.indexOf(folderId)
      const nextOrder = prev.order.filter((item) => item !== folderId)
      if (target.appIds.length > 0) {
        nextOrder.splice(idx >= 0 ? idx : nextOrder.length, 0, ...target.appIds)
      }
      const nextPositions = { ...prev.positions }
      delete nextPositions[folderId]
      commit({ folders: nextFolders, order: nextOrder, positions: nextPositions })
      if (prev.openFolderId === folderId) {
        set({ openFolderId: null })
      }
    },
    addAppToFolder: (folderId, appId) => {
      const prev = get()
      if (!prev.folders.some((f) => f.id === folderId)) return
      const nextFolders = prev.folders.map((f) => {
        const filtered = f.appIds.filter((a) => a !== appId)
        return f.id === folderId ? { ...f, appIds: [...filtered, appId] } : { ...f, appIds: filtered }
      })
      const nextOrder = prev.order.filter((item) => item !== appId)
      const nextPositions = { ...prev.positions }
      delete nextPositions[appId]
      commit({ folders: nextFolders, order: nextOrder, positions: nextPositions })
    },
    removeAppFromFolder: (folderId, appId) => {
      const prev = get()
      const nextFolders = prev.folders.map((f) =>
        f.id === folderId ? { ...f, appIds: f.appIds.filter((a) => a !== appId) } : f,
      )
      const nextOrder = prev.order.includes(appId) ? prev.order : [...prev.order, appId]
      commit({ folders: nextFolders, order: nextOrder })
    },
    hydrateFolders: (folders) => {
      commit({ folders: sanitizeFolders(folders) })
    },
    reset: () => {
      commit({
        show: true,
        autoArrange: true,
        alignToGrid: false,
        freeWidgets: true,
        order: [],
        positions: {},
        folders: [],
      })
      set({ openFolderId: null })
    },
    setMobileSize: (mobileSize) => commit({ mobileSize }),
    setMobileOrder: (mobileOrder) => commit({ mobileOrder }),
    resetMobile: () => commit({ mobileSize: DEFAULTS.mobileSize, mobileOrder: [] }),
  }
})
