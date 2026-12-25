import { useEffect, useRef } from 'react'
import { Terminal } from 'xterm'
import { FitAddon } from '@xterm/addon-fit'
import { WebglAddon } from 'xterm-addon-webgl'
import { copyTextToClipboard } from '@/api/agent'
import { useIsMobileLayout } from '@/hooks/useIsMobileLayout'
import { usePinchZoom } from '@/hooks/usePinchZoom'
import { useTerminalSession } from '@/hooks/useTerminalSession'
import { useThemeStore } from '@/store/themeStore'

const cssVar = (name: string) => {
  if (typeof window === 'undefined') return `var(${name})`
  return getComputedStyle(document.documentElement).getPropertyValue(name).trim() || `var(${name})`
}

const createXtermTheme = () => ({
  background: cssVar('--terminal-bg'),
  foreground: cssVar('--terminal-fg'),
  cursor: cssVar('--terminal-cursor'),
  cursorAccent: cssVar('--terminal-cursor-accent'),
  selectionBackground: cssVar('--terminal-selection-bg'),
  selectionInactiveBackground: cssVar('--terminal-selection-bg'),
  selectionForeground: cssVar('--terminal-selection-fg'),
  black: cssVar('--terminal-black'),
  red: cssVar('--terminal-red'),
  green: cssVar('--terminal-green'),
  yellow: cssVar('--terminal-yellow'),
  blue: cssVar('--terminal-blue'),
  magenta: cssVar('--terminal-magenta'),
  cyan: cssVar('--terminal-cyan'),
  white: cssVar('--terminal-white'),
  brightBlack: cssVar('--terminal-bright-black'),
  brightRed: cssVar('--terminal-bright-red'),
  brightGreen: cssVar('--terminal-bright-green'),
  brightYellow: cssVar('--terminal-bright-yellow'),
  brightBlue: cssVar('--terminal-bright-blue'),
  brightMagenta: cssVar('--terminal-bright-magenta'),
  brightCyan: cssVar('--terminal-bright-cyan'),
  brightWhite: cssVar('--terminal-bright-white'),
})

export interface TerminalTabPaneProps {
  authenticated?: boolean
  active: boolean
  target?: string
  cwd?: string
  initialSessionId?: string
  onSessionChange?: (sessionId: string | null) => void
  fontFamily: string
  fontSize: number
  onZoom: (step: number) => void
  onStatusChange?: (connected: boolean, error: boolean, reconnecting: boolean) => void
  onStart?: (start: (target?: string) => Promise<void>) => void
  onSendInput?: (fn: (cmd: string) => Promise<void>) => void
  onConsumeSelection?: (consume: () => string) => void
}

export function TerminalTabPane({
  authenticated,
  active,
  target = 'local',
  cwd,
  initialSessionId,
  onSessionChange,
  fontFamily,
  fontSize,
  onZoom,
  onStatusChange,
  onStart,
  onSendInput,
  onConsumeSelection,
}: TerminalTabPaneProps) {
  const onSessionChangeRef = useRef(onSessionChange)
  onSessionChangeRef.current = onSessionChange

  const {
    starting, connected, reconnecting, error,
    start, attach, sendInput, updateTerminalSize, setOutputListener,
  } = useTerminalSession({
    initialSessionId,
    onSessionChange: (sid) => onSessionChangeRef.current?.(sid),
    onSessionInvalid: () => {
      onSessionChangeRef.current?.(null)
      if (xtermRef.current) {
        xtermRef.current.clear()
        xtermRef.current.reset()
      }
      void start(target, cwd)
    },
  })

  const viewportRef = useRef<HTMLDivElement | null>(null)
  const themeMode = useThemeStore((s) => s.mode)
  const isMobileLayout = useIsMobileLayout()
  const xtermRef = useRef<Terminal | null>(null)
  const fitRef = useRef<FitAddon | null>(null)
  const pendingOutputRef = useRef<string[]>([])
  const outputRafRef = useRef<number | null>(null)
  const firstFontSyncRef = useRef(true)

  const zoomRef = useRef(onZoom)
  zoomRef.current = onZoom
  usePinchZoom(viewportRef, (step) => zoomRef.current(step))

  const onStartRef = useRef(onStart)
  onStartRef.current = onStart
  useEffect(() => {
    onStartRef.current?.((next?: string) => start(next ?? target, cwd))
  }, [start, target, cwd])

  const onSendInputRef = useRef(onSendInput)
  onSendInputRef.current = onSendInput
  useEffect(() => {
    onSendInputRef.current?.(sendInput)
  }, [sendInput])

  const onConsumeSelectionRef = useRef(onConsumeSelection)
  onConsumeSelectionRef.current = onConsumeSelection
  useEffect(() => {
    onConsumeSelectionRef.current?.(() => {
      const nativeSel = typeof window !== 'undefined' ? window.getSelection() : null
      const nativeText = nativeSel?.toString() ?? ''
      if (nativeText) {
        nativeSel?.removeAllRanges()
        return nativeText
      }
      const x = xtermRef.current
      if (!x || !x.hasSelection()) return ''
      const picked = x.getSelection()
      x.clearSelection()
      return picked
    })
  }, [])

  const onStatusChangeRef = useRef(onStatusChange)
  onStatusChangeRef.current = onStatusChange
  useEffect(() => {
    onStatusChangeRef.current?.(connected, !!error, reconnecting)
  }, [connected, error, reconnecting])

  const hasMountedRef = useRef(false)
  useEffect(() => {
    if (!authenticated || hasMountedRef.current) return
    hasMountedRef.current = true
    if (initialSessionId) {
      attach(initialSessionId)
    } else {
      void start(target, cwd)
    }
  }, [authenticated, initialSessionId, attach, start, target, cwd])

  useEffect(() => {
    const host = viewportRef.current
    if (!host || xtermRef.current) return
    const xterm = new Terminal({
      cursorBlink: true,
      fontFamily,
      fontSize,
      lineHeight: 1.22,
      convertEol: true,
      scrollback: 5000,
      allowTransparency: false,
      theme: createXtermTheme(),
    })
    const fit = new FitAddon()
    fitRef.current = fit
    xterm.loadAddon(fit)
    xterm.open(host)
    // Use GPU-accelerated WebGL on desktop only; keep DOM rows on mobile for native OS text selection
    let webglAddon: WebglAddon | null = null
    if (!isMobileLayout) {
      try {
        const addon = new WebglAddon()
        addon.onContextLoss(() => {
          addon.dispose()
          if (webglAddon === addon) webglAddon = null
        })
        xterm.loadAddon(addon)
        webglAddon = addon
      } catch {
        webglAddon = null
      }
    }
    xtermRef.current = xterm

    xterm.attachCustomKeyEventHandler((event) => {
      if (event.type !== 'keydown') return true
      const mod = event.ctrlKey || event.metaKey
      const key = event.key.toLowerCase()
      if (mod && !event.altKey && ['+', '=', '-', '_', '0'].includes(key)) {
        event.preventDefault()
        zoomRef.current(key === '0' ? 0 : key === '+' || key === '=' ? 1 : -1)
        return false
      }
      if (mod && key === 'c' && (event.shiftKey || xterm.hasSelection() || Boolean(window.getSelection()?.toString()))) {
        const nativeText = window.getSelection()?.toString() ?? ''
        const text = nativeText || xterm.getSelection()
        if (text) {
          void copyTextToClipboard(text).catch(() => undefined)
          if (nativeText) window.getSelection()?.removeAllRanges()
          xterm.clearSelection()
        }
        return false
      }
      if (mod && event.shiftKey && key === 'v') {
        event.preventDefault()
        void navigator.clipboard?.readText().then((text) => text && xterm.paste(text)).catch(() => undefined)
        return false
      }
      return true
    })

    const syncSize = () => {
      if (!xtermRef.current || !fitRef.current || !viewportRef.current?.isConnected) return
      fitRef.current.fit()
      updateTerminalSize(xtermRef.current.cols, xtermRef.current.rows)
    }

    let wheelAcc = 0
    const onWheel = (event: WheelEvent) => {
      if (!event.ctrlKey) return
      event.preventDefault()
      wheelAcc += event.deltaY
      if (Math.abs(wheelAcc) < 30) return
      zoomRef.current(wheelAcc < 0 ? 1 : -1)
      wheelAcc = 0
    }
    let resizeRaf: number | null = null
    const scheduleSyncSize = () => {
      if (resizeRaf !== null) cancelAnimationFrame(resizeRaf)
      resizeRaf = requestAnimationFrame(() => {
        resizeRaf = null
        syncSize()
      })
    }
    host.addEventListener('wheel', onWheel, { passive: false })
    const ro = new ResizeObserver(scheduleSyncSize)
    ro.observe(host)
    window.addEventListener('resize', scheduleSyncSize)
    const d = xterm.onData((v) => void sendInput(v))
    const initRaf = requestAnimationFrame(() => { syncSize(); xterm.focus() })
    return () => {
      cancelAnimationFrame(initRaf)
      if (resizeRaf !== null) cancelAnimationFrame(resizeRaf)
      ro.disconnect()
      host.removeEventListener('wheel', onWheel)
      window.removeEventListener('resize', scheduleSyncSize)
      d.dispose()
      setOutputListener(null)
      webglAddon?.dispose()
      fitRef.current = null
      xterm.dispose()
      xtermRef.current = null
    }
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    const flushOutput = () => {
      outputRafRef.current = null
      if (pendingOutputRef.current.length === 0) return
      const batch = pendingOutputRef.current.join('')
      pendingOutputRef.current = []
      xtermRef.current?.write(batch)
    }
    setOutputListener((chunk) => {
      pendingOutputRef.current.push(chunk)
      if (outputRafRef.current === null) {
        outputRafRef.current = requestAnimationFrame(flushOutput)
      }
    })
    return () => {
      if (outputRafRef.current !== null) {
        cancelAnimationFrame(outputRafRef.current)
        outputRafRef.current = null
      }
      pendingOutputRef.current = []
      setOutputListener(null)
    }
  }, [setOutputListener])

  useEffect(() => {
    if (!connected || !active) return
    const raf = requestAnimationFrame(() => {
      fitRef.current?.fit()
      const x = xtermRef.current
      if (x) {
        updateTerminalSize(x.cols, x.rows)
        x.focus()
      }
    })

    let cancelled = false
    void document.fonts.ready.then(() => {
      if (cancelled) return
      fitRef.current?.fit()
      const x = xtermRef.current
      if (x) updateTerminalSize(x.cols, x.rows)
    })

    return () => {
      cancelled = true
      cancelAnimationFrame(raf)
    }
  }, [connected, active, updateTerminalSize])

  useEffect(() => {
    const x = xtermRef.current
    if (!x) return
    if (firstFontSyncRef.current) {
      firstFontSyncRef.current = false
      return
    }
    x.options.fontFamily = 'serif'
    requestAnimationFrame(() => {
      x.options.fontFamily = fontFamily
      x.options.fontSize = fontSize
      requestAnimationFrame(() => { fitRef.current?.fit(); updateTerminalSize(x.cols, x.rows) })
    })
  }, [fontFamily, fontSize, updateTerminalSize])

  useEffect(() => {
    const timer = window.setTimeout(() => {
      if (xtermRef.current) xtermRef.current.options.theme = createXtermTheme()
    }, 60)
    return () => window.clearTimeout(timer)
  }, [themeMode])

  useEffect(() => { if (starting) xtermRef.current?.reset() }, [starting])

  return (
    <div
      className="ht-pane"
      style={{
        visibility: active ? 'visible' : 'hidden',
        zIndex: active ? 1 : 0,
        pointerEvents: active ? 'auto' : 'none',
      }}
      onClick={() => {
        const hasNativeSel = Boolean(typeof window !== 'undefined' && window.getSelection()?.toString())
        if (!hasNativeSel && !xtermRef.current?.hasSelection()) {
          xtermRef.current?.focus()
        }
      }}
    >
      <div ref={viewportRef} className="flex min-h-0 min-w-0 flex-1" />
    </div>
  )
}
