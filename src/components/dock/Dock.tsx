import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import { EyeOff, PanelBottom, X } from 'lucide-react'
import { useWindowStore, selectAutoHideDock, selectFocusedId, selectWindows } from '@/store/windowStore'
import { useAuthStore } from '@/store/authStore'
import { useThemeStore } from '@/store/themeStore'
import { AppIcon } from '@/components/common/AppIcon'
import { canAccessWindow } from '@/components/desktop/windowRegistry'
import type { WindowKind, WindowState } from '@/types'
import { useI18n, windowTitleKey } from '@/lib/i18n'

const DOCK_ITEMS: { kind: WindowKind; label: string }[] = [
  { kind: 'apps', label: 'Docker' },
  { kind: 'projects', label: 'Projects' },
  { kind: 'tunnels', label: 'Cloudflare' },
  { kind: 'profile', label: 'Profile' },
  { kind: 'host-terminal', label: 'Host Terminal' },
  { kind: 'system', label: 'System' },
  { kind: 'settings', label: 'Settings' },
  { kind: 'users', label: 'Users' },
  { kind: 'database', label: 'Database' },
  { kind: 'system-logs', label: 'System Logs' },
  { kind: 'file-manager', label: 'Files' },
  { kind: 'file-editor', label: 'Code Editor' },
  { kind: 'docs', label: 'Docs & Articles' },
  { kind: 'widgets', label: 'Widgets' },
  { kind: 'speedtest', label: 'Speed Test' },
  { kind: 'hosting', label: 'Hosting' },
  { kind: 'firewall', label: 'Firewall' },
  { kind: 'email', label: 'Email' },
  { kind: 'kvm', label: 'KVM Display' },
  { kind: 'app-catalog', label: 'App Catalog' },
  { kind: 'app-licenses', label: 'Lisensi Aplikasi' },
  { kind: 'changelog', label: 'Changelog' },
]

type DockMenuState = {
  x: number
  y: number
  kind: WindowKind
  windowId?: string
} | null

interface DockEntry {
  key: string
  kind: WindowKind
  label: string
  related: WindowState[]
  iconKey?: string
  iconColor?: string
  windowId?: string
}

const CONTEXT_MENU_WIDTH = 178
const CONTEXT_MENU_ESTIMATED_HEIGHT = 108
const menuButtonClass = 'group flex w-full items-center gap-2.5 rounded-lg px-2.5 py-2 text-left text-[12px] font-medium transition cursor-pointer'

const DOCK_SIZE_CFG = {
  small: {
    bar: { panel: 'gap-1.5 px-3 pb-2.5 pt-1.5', compact: 'gap-1 px-2 pb-2.5 pt-1.5', floating: 'gap-2 px-3 pb-3 pt-2' },
    box: { compact: 'h-[28px] w-[28px] rounded-lg', normal: 'h-[32px] w-[32px] rounded-lg' },
    icon: { compact: 16, normal: 18 },
  },
  medium: {
    bar: { panel: 'gap-2 px-4 pb-3 pt-2', compact: 'gap-1.5 px-2.5 pb-3 pt-2', floating: 'gap-2.5 px-3.5 pb-4 pt-2.5' },
    box: { compact: 'h-[32px] w-[32px] rounded-lg', normal: 'h-[38px] w-[38px] rounded-xl' },
    icon: { compact: 19, normal: 22 },
  },
  large: {
    bar: { panel: 'gap-2.5 px-5 pb-3.5 pt-2.5', compact: 'gap-2 px-3 pb-3.5 pt-2.5', floating: 'gap-3 px-4 pb-4 pt-3' },
    box: { compact: 'h-[40px] w-[40px] rounded-xl', normal: 'h-[46px] w-[46px] rounded-xl' },
    icon: { compact: 23, normal: 26 },
  },
} as const

export function Dock() {
  const { t } = useI18n()
  const { openWindow, focusWindow, minimizeWindow, toggleDockAutoHide, closeWindowsByKind, closeWindow } = useWindowStore()
  const autoHideDock = useWindowStore(selectAutoHideDock)
  const focusedId = useWindowStore(selectFocusedId)
  const windows = useWindowStore(selectWindows)
  const desktopIconStyle = useThemeStore((state) => state.desktopIconStyle)
  const dockStyle = useThemeStore((state) => state.dockStyle)
  const dockSize = useThemeStore((state) => state.dockSize)
  const role = useAuthStore((state) => state.user?.role)

  const [hovered, setHovered] = useState<string | null>(null)
  const [revealed, setRevealed] = useState(false)
  const [menu, setMenu] = useState<DockMenuState>(null)
  const dockRef = useRef<HTMLDivElement | null>(null)
  const dockHideTimerRef = useRef<number | null>(null)

  const visibleDockItems = useMemo<DockEntry[]>(() => {
    const builtin: DockEntry[] = DOCK_ITEMS
      .filter((item) => canAccessWindow(item.kind, role))
      .map((item) => ({
        key: item.kind,
        kind: item.kind,
        label: t(windowTitleKey(item.kind)),
        related: windows.filter((windowItem) => windowItem.kind === item.kind),
      }))
      .filter((entry) => entry.related.length > 0)

    const installedEntries: DockEntry[] = canAccessWindow('installed-app', role)
      ? windows
          .filter((windowItem) => windowItem.kind === 'installed-app')
          .map((windowItem) => ({
            key: windowItem.id,
            kind: 'installed-app' as WindowKind,
            label:
              typeof windowItem.params?.appName === 'string' && windowItem.params.appName
                ? windowItem.params.appName
                : windowItem.title,
            related: [windowItem],
            iconKey: typeof windowItem.params?.iconKey === 'string' ? windowItem.params.iconKey : undefined,
            iconColor: typeof windowItem.params?.iconColor === 'string' ? windowItem.params.iconColor : undefined,
            windowId: windowItem.id,
          }))
      : []

    return [...builtin, ...installedEntries]
  }, [role, t, windows])
  const openKinds = useMemo(() => [...new Set(windows.map((windowItem) => windowItem.kind))], [windows])
  const hasMaximizedWindow = useMemo(
    () => windows.some((windowItem) => !windowItem.isMinimized && windowItem.isMaximized),
    [windows],
  )
  const hasFullscreenWindow = useMemo(
    () => windows.some((windowItem) => !windowItem.isMinimized && windowItem.isFullscreen),
    [windows],
  )
  const hasExpandedWindow = hasMaximizedWindow || hasFullscreenWindow
  const forceAutoHideDock = autoHideDock || hasExpandedWindow

  useEffect(() => {
    const handleClickAway = () => setMenu(null)
    const handleEscape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setMenu(null)
    }

    window.addEventListener('click', handleClickAway)
    window.addEventListener('contextmenu', handleClickAway)
    window.addEventListener('keydown', handleEscape)

    return () => {
      window.removeEventListener('click', handleClickAway)
      window.removeEventListener('contextmenu', handleClickAway)
      window.removeEventListener('keydown', handleEscape)
      if (dockHideTimerRef.current) window.clearTimeout(dockHideTimerRef.current)
    }
  }, [])

  const clearDockHideTimer = () => {
    if (dockHideTimerRef.current) {
      window.clearTimeout(dockHideTimerRef.current)
      dockHideTimerRef.current = null
    }
  }

  const revealDock = () => {
    clearDockHideTimer()
    setRevealed(true)
  }

  const scheduleDockHide = useCallback(() => {
    clearDockHideTimer()
    if (!forceAutoHideDock) return
    dockHideTimerRef.current = window.setTimeout(() => {
      const activeElement = document.activeElement
      const dockContainsFocus = !!(dockRef.current && activeElement instanceof Node && dockRef.current.contains(activeElement))
      if (dockContainsFocus) return
      setRevealed(false)
      setHovered(null)
    }, 900)
  }, [forceAutoHideDock])

  useEffect(() => {
    if (!visibleDockItems.length) {
      setRevealed(false)
      return
    }

    if (!forceAutoHideDock) {
      setRevealed(true)
      return
    }

    scheduleDockHide()
  }, [forceAutoHideDock, visibleDockItems.length, scheduleDockHide])

  const dockLayerClass = 'z-[62000]'
  const revealHandleLayerClass = 'z-[61990]'
  const dockSurfaceClass = 'border-[var(--win-border)] text-[var(--dock-surface-text)] shadow-[var(--dock-surface-shadow)]'
  const itemIdleClass = 'border border-[var(--dock-item-border)] bg-[var(--dock-item-idle-bg)] text-[var(--dock-item-idle-text)] shadow-[var(--dock-item-idle-shadow)]'
  const itemOpenClass = 'border border-[var(--dock-item-border)] bg-[var(--dock-item-open-bg)] text-[var(--win-text)] shadow-[var(--dock-item-open-shadow)]'
  const tooltipClass = 'bg-[var(--dock-tooltip-bg)] text-[var(--dock-tooltip-text)] shadow-[var(--dock-tooltip-shadow)]'
  const menuPanelClass = 'border-[var(--dock-menu-border)] bg-[var(--dock-menu-bg)] text-[var(--dock-surface-text)] shadow-[var(--dock-menu-shadow)]'
  const menuButtonToneClass = 'text-[var(--dock-surface-text)] hover:bg-[var(--panel-primary-bg)] hover:text-[var(--win-text)]'
  const menuDangerToneClass = 'text-[var(--panel-danger-text)] hover:bg-[var(--panel-danger-bg)] hover:text-[var(--panel-danger-text)]'
  const menuIconWrapClass = 'bg-[var(--dock-menu-icon-bg)] text-[var(--dock-surface-text)]'
  const menuIconActiveClass = 'bg-[var(--dock-menu-active-icon-bg)] text-[var(--panel-success-text)]'
  const menuDangerIconClass = 'bg-[var(--dock-menu-danger-icon-bg)] text-[var(--panel-danger-text)]'
  const isDockVisible = !forceAutoHideDock || revealed
  const dockTransformClass = isDockVisible
    ? 'translate-y-0 opacity-100'
    : 'translate-y-[calc(100%+18px)] opacity-100'

  const isPanelDock = dockStyle === 'panel'
  const isCompactDock = dockStyle === 'compact'
  const sizeCfg = DOCK_SIZE_CFG[dockSize] ?? DOCK_SIZE_CFG.medium
  const dockWrapperPositionClass = isPanelDock
    ? 'fixed bottom-0 left-0 right-0 flex flex-col items-center'
    : 'fixed left-1/2 bottom-[10px] flex -translate-x-1/2 flex-col items-center gap-1.5'
  const dockBarClass = isPanelDock
    ? `relative flex w-full items-center justify-center overflow-visible rounded-none border-t border-x-0 border-b-0 backdrop-blur-[24px] ${sizeCfg.bar.panel} ${dockSurfaceClass}`
    : isCompactDock
      ? `relative flex max-w-[calc(100vw-16px)] items-end overflow-visible rounded-xl border backdrop-blur-[24px] ${sizeCfg.bar.compact} ${dockSurfaceClass}`
      : `relative flex max-w-[calc(100vw-16px)] items-end overflow-visible rounded-2xl border backdrop-blur-[24px] ${sizeCfg.bar.floating} ${dockSurfaceClass}`
  const dockItemBoxClass = `flex items-center justify-center cursor-pointer ${isCompactDock ? sizeCfg.box.compact : sizeCfg.box.normal}`
  const dockIconPx = isCompactDock ? sizeCfg.icon.compact : sizeCfg.icon.normal

  return (
    <>
      {forceAutoHideDock && !revealed && visibleDockItems.length > 0 && (
        <button
          id="dock-reveal-handle"
          onMouseEnter={revealDock}
          onFocus={revealDock}
          className={`fixed left-1/2 bottom-2 h-[5px] w-[52px] -translate-x-1/2 rounded-full border-0 bg-[var(--dock-reveal-bg)] shadow-[var(--dock-reveal-shadow)] transition hover:scale-105 ${revealHandleLayerClass}`}
        />
      )}

      <div
        ref={dockRef}
        className={`${dockWrapperPositionClass} transition-[transform,opacity] duration-200 ${dockLayerClass} ${dockTransformClass} ${isDockVisible ? 'pointer-events-auto' : 'pointer-events-none'}`}
        onMouseEnter={revealDock}
        onMouseLeave={() => {
          setHovered(null)
          scheduleDockHide()
        }}
      >
        {visibleDockItems.length > 0 && (
          <motion.div
            layout
            id="desktop-dock"
            className={dockBarClass}
            transition={{ duration: 0.15, ease: [0.16, 1, 0.3, 1] }}
          >
            <AnimatePresence mode="popLayout">
              {visibleDockItems.map((item) => {
                const related = item.related
                const isOpen = item.windowId ? true : openKinds.includes(item.kind)
                const isHovered = hovered === item.key
                const isFocused = related.some((w) => w.id === focusedId && !w.isMinimized)
                const allMinimized = related.length > 0 && related.every((w) => w.isMinimized)
                const hasVisible = related.some((w) => !w.isMinimized)

                return (
                  <motion.div
                    key={item.key}
                    layout
                    initial={{ opacity: 0, scale: 0.7, y: 6 }}
                    animate={{ opacity: 1, scale: 1, y: 0 }}
                    exit={{ opacity: 0, scale: 0.7, y: 6 }}
                    transition={{ duration: 0.15, ease: [0.16, 1, 0.3, 1] }}
                    className="relative flex cursor-pointer flex-col items-center select-none"
                    onContextMenu={(event) => {
                      event.preventDefault()
                      event.stopPropagation()
                      const nextX = Math.min(event.clientX, window.innerWidth - CONTEXT_MENU_WIDTH - 12)
                      const nextY = Math.min(event.clientY, window.innerHeight - CONTEXT_MENU_ESTIMATED_HEIGHT - 12)
                      setMenu({ x: nextX, y: nextY, kind: item.kind, windowId: item.windowId })
                    }}
                    onMouseEnter={() => setHovered(item.key)}
                    onMouseLeave={() => setHovered((current) => (current === item.key ? null : current))}
                    onClick={() => {
                      const visible = [...related].reverse().find((windowItem) => !windowItem.isMinimized)
                      const minimized = [...related].reverse().find((windowItem) => windowItem.isMinimized)
                      const isCurrentlyActive = visible && visible.id === focusedId

                      if (isCurrentlyActive) {
                        minimizeWindow(visible.id)
                        return
                      }
                      if (visible) {
                        focusWindow(visible.id)
                        return
                      }
                      if (minimized) {
                        focusWindow(minimized.id)
                        return
                      }
                      openWindow(item.kind)
                    }}
                  >
                    <AnimatePresence>
                      {isHovered && (
                        <motion.div
                          initial={{ opacity: 0, y: 4, scale: 0.92 }}
                          animate={{ opacity: 1, y: 0, scale: 1 }}
                          exit={{ opacity: 0, y: 4, scale: 0.92 }}
                          transition={{ duration: 0.12 }}
                          className={`pointer-events-none absolute bottom-full mb-2.5 whitespace-nowrap rounded-full px-3 py-1 text-[11px] font-semibold tracking-wide border border-white/10 ${tooltipClass}`}
                        >
                          {item.label}
                        </motion.div>
                      )}
                    </AnimatePresence>

                    <motion.div
                      whileHover={{ scale: 1.1, y: -2 }}
                      whileTap={{ scale: 0.92 }}
                      transition={{ type: 'spring', stiffness: 450, damping: 24 }}
                      className={[
                        dockItemBoxClass,
                        desktopIconStyle === 'plain'
                          ? 'hover:bg-white/10'
                          : isOpen
                            ? itemOpenClass
                            : itemIdleClass,
                      ].join(' ')}
                    >
                      <AppIcon
                        kind={item.kind}
                        iconKey={item.iconKey}
                        iconColor={item.iconColor}
                        size={dockIconPx}
                        style={{ filter: 'var(--dock-icon-filter)' }}
                      />
                    </motion.div>

                    <div className="pointer-events-none absolute -bottom-[11px] left-0 right-0 flex h-1.5 items-center justify-center gap-1">
                      {isFocused ? (
                        <div className="h-[3px] w-3.5 rounded-full bg-[var(--panel-primary-solid)] transition-all duration-150" />
                      ) : hasVisible ? (
                        <div className="h-1.5 w-1.5 rounded-full bg-[var(--panel-primary-solid)] opacity-90 transition-all duration-150" />
                      ) : allMinimized ? (
                        <div className="h-1.5 w-1.5 rounded-full bg-[var(--panel-warning-text)] transition-all duration-150" />
                      ) : isOpen ? (
                        <div className="h-1.5 w-1.5 rounded-full bg-[var(--dock-indicator-visible-bg)] opacity-70 transition-all duration-150" />
                      ) : null}
                      {related.length > 1 && (
                        <span className="text-[9px] font-bold text-[var(--text-secondary)] font-mono leading-none">
                          {related.length}
                        </span>
                      )}
                    </div>
                  </motion.div>
                )
              })}
            </AnimatePresence>
          </motion.div>
        )}
      </div>

      {menu && (
        <div
          id="dock-context-menu"
          onClick={(event) => event.stopPropagation()}
          className={`fixed z-[62250] w-[178px] rounded-xl border p-1 backdrop-blur-[16px] ${menuPanelClass}`}
          style={{ left: menu.x, top: menu.y }}
        >
          <button
            id="dock-menu-toggle-autohide"
            onClick={() => {
              toggleDockAutoHide()
              setMenu(null)
            }}
            className={`${menuButtonClass} ${menuButtonToneClass}`}
          >
            <div className={`flex h-7 w-7 shrink-0 items-center justify-center rounded-md ${autoHideDock ? menuIconActiveClass : menuIconWrapClass}`}>
              {autoHideDock ? <EyeOff size={14} /> : <PanelBottom size={14} />}
            </div>
            <div className="min-w-0 flex-1 truncate">
              {autoHideDock ? t('dock.disableAutoHide') : t('dock.enableAutoHide')}
            </div>
          </button>

          <button
            id="dock-menu-close-group"
            onClick={() => {
              if (menu.windowId) {
                closeWindow(menu.windowId)
              } else {
                closeWindowsByKind(menu.kind)
              }
              setMenu(null)
            }}
            className={`${menuButtonClass} ${menuDangerToneClass}`}
          >
            <div className={`flex h-7 w-7 shrink-0 items-center justify-center rounded-md ${menuDangerIconClass}`}>
              <X size={14} />
            </div>
            <div className="min-w-0 flex-1 truncate">
              {t('common.closeAll')}
            </div>
          </button>
        </div>
      )}
    </>
  )
}
