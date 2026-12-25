import { useCallback, useEffect, useRef, useState } from 'react'
import { closeTerminalSession, listTerminalSessions, startTerminalSession } from '@/api/agent'
import { runtimeLogger } from '@/lib/runtimeLogger'
import {
  HEARTBEAT_MS,
  INPUT_SILENCE_MS,
  MAX_PENDING_INPUT,
  PROBE_TIMEOUT_MS,
  RECONNECT_MAX_ATTEMPTS,
  STALE_AFTER_MS,
  WATCHDOG_MS,
  mapKeyToTerminalInput,
  reconnectDelay,
  resolveTerminalSocketUrl,
  type TerminalSocketMessage,
} from './terminalKeyMap'

export interface UseTerminalSessionOptions {
  initialSessionId?: string | null
  onSessionChange?: (sessionId: string | null) => void
  onSessionInvalid?: (sessionId: string) => void
}

export function useTerminalSession(options?: UseTerminalSessionOptions) {
  const optionsRef = useRef(options)
  optionsRef.current = options

  const [sessionId, setSessionId] = useState<string | null>(null)
  const [starting, setStarting] = useState(false)
  const [connected, setConnected] = useState(false)
  const [reconnecting, setReconnecting] = useState(false)
  const [closed, setClosed] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [closedByUser, setClosedByUser] = useState(false)

  const socketRef = useRef<WebSocket | null>(null)
  const sessionIdRef = useRef<string | null>(null)
  const targetRef = useRef('local')
  const cwdRef = useRef<string | undefined>(undefined)
  const manualCloseRef = useRef(false)
  const backendClosedRef = useRef(false)
  const startInFlightRef = useRef(false)
  const sessionEpochRef = useRef(0)
  const attemptRef = useRef(0)
  const reconnectTimerRef = useRef<number | null>(null)
  const heartbeatRef = useRef<number | null>(null)
  const watchdogRef = useRef<number | null>(null)
  const lastRxRef = useRef(0)
  const lastInputRef = useRef(0)
  const probeAtRef = useRef(0)
  const pendingInputRef = useRef<string[]>([])
  const terminalSizeRef = useRef({ cols: 120, rows: 32 })
  const outputListenerRef = useRef<((chunk: string) => void) | null>(null)
  const connectSocketRef = useRef<(id: string, epoch: number, replay?: boolean) => void>(() => {})
  const startRef = useRef<(target?: string, cwd?: string) => Promise<void>>(async () => {})

  const clearTimers = useCallback(() => {
    if (reconnectTimerRef.current !== null) window.clearTimeout(reconnectTimerRef.current)
    if (heartbeatRef.current !== null) window.clearInterval(heartbeatRef.current)
    if (watchdogRef.current !== null) window.clearInterval(watchdogRef.current)
    reconnectTimerRef.current = heartbeatRef.current = watchdogRef.current = null
  }, [])

  const cleanupSocket = useCallback((closeActive = true) => {
    const socket = socketRef.current
    socketRef.current = null
    if (heartbeatRef.current !== null) window.clearInterval(heartbeatRef.current)
    if (watchdogRef.current !== null) window.clearInterval(watchdogRef.current)
    heartbeatRef.current = watchdogRef.current = null

    if (!closeActive || !socket) return
    socket.onmessage = socket.onerror = socket.onclose = null
    if (socket.readyState === WebSocket.CONNECTING) socket.onopen = () => socket.close()
    else if (socket.readyState === WebSocket.OPEN) socket.close()
  }, [])

  const releaseSession = useCallback(async (id: string | null) => {
    if (!id) return
    try {
      await closeTerminalSession(id)
    } catch (err) {
      runtimeLogger.warn('terminal', 'release session failed', { sessionId: id, error: err })
    }
  }, [])

  const close = useCallback(async () => {
    manualCloseRef.current = true
    setClosedByUser(true)
    clearTimers()
    cleanupSocket(true)
    pendingInputRef.current = []

    const id = sessionIdRef.current
    sessionIdRef.current = null
    setSessionId(null)
    optionsRef.current?.onSessionChange?.(null)
    setConnected(false)
    setReconnecting(false)
    setClosed(true)

    await releaseSession(id)
  }, [cleanupSocket, clearTimers, releaseSession])

  const scheduleReconnect = useCallback((epoch: number, immediate = false) => {
    if (manualCloseRef.current || backendClosedRef.current) return
    if (sessionEpochRef.current !== epoch || !sessionIdRef.current) return
    if (reconnectTimerRef.current !== null) {
      if (!immediate) return
      window.clearTimeout(reconnectTimerRef.current)
      reconnectTimerRef.current = null
    }

    attemptRef.current += 1
    if (attemptRef.current > RECONNECT_MAX_ATTEMPTS) {
      setReconnecting(false)
      setClosed(true)
      setError('Koneksi terminal terputus. Klik Reconnect untuk memulai ulang.')
      return
    }

    setConnected(false)
    setReconnecting(true)
    reconnectTimerRef.current = window.setTimeout(() => {
      reconnectTimerRef.current = null
      const id = sessionIdRef.current
      if (!id || manualCloseRef.current || sessionEpochRef.current !== epoch) return
      connectSocketRef.current(id, epoch, false)
    }, immediate ? 0 : reconnectDelay(attemptRef.current))
  }, [])

  const connectSocket = useCallback((nextId: string, epoch: number, replay = false) => {
    cleanupSocket(true)
    const socket = new WebSocket(resolveTerminalSocketUrl(nextId, replay))
    socketRef.current = socket
    let hasOpened = false
    const isCurrent = () => socketRef.current === socket && sessionIdRef.current === nextId && sessionEpochRef.current === epoch

    socket.onopen = () => {
      if (!isCurrent()) return
      hasOpened = true
      attemptRef.current = 0
      lastRxRef.current = Date.now()
      setConnected(true)
      setReconnecting(false)
      setClosed(false)
      setError(null)

      socket.send(JSON.stringify({ type: 'resize', ...terminalSizeRef.current }))
      const pending = pendingInputRef.current
      pendingInputRef.current = []
      for (const data of pending) socket.send(JSON.stringify({ type: 'input', data }))

      probeAtRef.current = 0
      lastInputRef.current = 0
      heartbeatRef.current = window.setInterval(() => {
        if (socket.readyState === WebSocket.OPEN) socket.send(JSON.stringify({ type: 'ping' }))
      }, HEARTBEAT_MS)
      // A half-open socket (sleep, network switch) still reports OPEN, so typed keys vanish.
      // Probe when input gets no echo, and drop the socket when the probe goes unanswered.
      // close() on a dead socket can wait long for the handshake, so detach it and reconnect now.
      const dropDead = () => {
        if (!isCurrent()) return
        cleanupSocket(true)
        setConnected(false)
        scheduleReconnect(epoch, true)
      }
      watchdogRef.current = window.setInterval(() => {
        const now = Date.now()
        if (now - lastRxRef.current > STALE_AFTER_MS) {
          dropDead()
          return
        }
        const probeAt = probeAtRef.current
        if (probeAt) {
          if (lastRxRef.current >= probeAt) probeAtRef.current = 0
          else if (now - probeAt > PROBE_TIMEOUT_MS) dropDead()
          return
        }
        const lastInput = lastInputRef.current
        if (lastInput > lastRxRef.current && now - lastInput > INPUT_SILENCE_MS && socket.readyState === WebSocket.OPEN) {
          probeAtRef.current = now
          socket.send(JSON.stringify({ type: 'ping' }))
        }
      }, WATCHDOG_MS)
    }

    socket.onmessage = (event) => {
      if (!isCurrent()) return
      lastRxRef.current = Date.now()
      try {
        const msg = JSON.parse(event.data) as TerminalSocketMessage
        if (msg.type === 'ready' || msg.type === 'pong') return
        if (msg.type === 'output' && msg.data) {
          outputListenerRef.current?.(msg.data)
          return
        }
        if (msg.type === 'closed') {
          backendClosedRef.current = true
          setConnected(false)
          setReconnecting(false)
          setClosed(true)
          optionsRef.current?.onSessionChange?.(null)
          return
        }
        if (msg.type === 'error') {
          const text = msg.error ?? 'Terminal error'
          if (/session not found/i.test(text)) {
            backendClosedRef.current = true
            setReconnecting(false)
            setClosed(true)
            setConnected(false)
            sessionIdRef.current = null
            setSessionId(null)
            optionsRef.current?.onSessionChange?.(null)
            optionsRef.current?.onSessionInvalid?.(nextId)
            void startRef.current(targetRef.current, cwdRef.current)
            return
          }
          setError(text)
        }
      } catch {
        const text = String(event.data ?? '')
        if (text) outputListenerRef.current?.(text)
      }
    }

    socket.onerror = () => {}
    socket.onclose = () => {
      if (socketRef.current === socket) socketRef.current = null
      if (sessionIdRef.current !== nextId || sessionEpochRef.current !== epoch) return
      clearTimers()
      setConnected(false)
      if (manualCloseRef.current || backendClosedRef.current) return

      if (!hasOpened) {
        backendClosedRef.current = true
        setReconnecting(false)
        setClosed(true)
        sessionIdRef.current = null
        setSessionId(null)
        optionsRef.current?.onSessionChange?.(null)
        optionsRef.current?.onSessionInvalid?.(nextId)
        void startRef.current(targetRef.current, cwdRef.current)
        return
      }

      scheduleReconnect(epoch)
    }
  }, [cleanupSocket, clearTimers, scheduleReconnect])

  useEffect(() => {
    connectSocketRef.current = connectSocket
  }, [connectSocket])

  const attach = useCallback((existingId: string) => {
    if (!existingId) return
    manualCloseRef.current = false
    backendClosedRef.current = false
    attemptRef.current = 0
    sessionEpochRef.current += 1
    const epoch = sessionEpochRef.current
    clearTimers()
    cleanupSocket(true)
    pendingInputRef.current = []
    setClosedByUser(false)
    setStarting(false)
    setError(null)
    setClosed(false)
    setConnected(false)
    setReconnecting(false)

    sessionIdRef.current = existingId
    setSessionId(existingId)

    void listTerminalSessions().then((activeSessions) => {
      if (sessionEpochRef.current !== epoch) return
      const found = Array.isArray(activeSessions) && activeSessions.some((s) => s.sessionId === existingId)
      if (!found) {
        sessionIdRef.current = null
        setSessionId(null)
        optionsRef.current?.onSessionChange?.(null)
        optionsRef.current?.onSessionInvalid?.(existingId)
        void startRef.current(targetRef.current, cwdRef.current)
        return
      }
      optionsRef.current?.onSessionChange?.(existingId)
      connectSocket(existingId, epoch, true)
    }).catch(() => {
      if (sessionEpochRef.current !== epoch) return
      optionsRef.current?.onSessionChange?.(existingId)
      connectSocket(existingId, epoch, true)
    })
  }, [cleanupSocket, clearTimers, connectSocket])

  const start = useCallback(async (target = 'local', cwd?: string) => {
    manualCloseRef.current = false
    backendClosedRef.current = false
    startInFlightRef.current = true
    targetRef.current = target
    cwdRef.current = cwd
    attemptRef.current = 0
    sessionEpochRef.current += 1
    const epoch = sessionEpochRef.current
    clearTimers()
    cleanupSocket(true)
    pendingInputRef.current = []
    setClosedByUser(false)
    setStarting(true)
    setError(null)
    setClosed(false)
    setConnected(false)
    setReconnecting(false)

    const prev = sessionIdRef.current
    sessionIdRef.current = null
    setSessionId(null)
    if (prev) {
      void releaseSession(prev)
    }

    try {
      const result = await startTerminalSession(target, cwd)
      if (sessionEpochRef.current !== epoch) {
        void releaseSession(result.sessionId)
        return
      }
      sessionIdRef.current = result.sessionId
      setSessionId(result.sessionId)
      optionsRef.current?.onSessionChange?.(result.sessionId)
      connectSocket(result.sessionId, epoch, false)
    } catch (err) {
      if (sessionEpochRef.current === epoch) {
        setError(err instanceof Error ? err.message : 'Gagal memulai terminal session')
      }
    } finally {
      if (sessionEpochRef.current === epoch) {
        setStarting(false)
        startInFlightRef.current = false
      }
    }
  }, [cleanupSocket, clearTimers, connectSocket, releaseSession])

  useEffect(() => {
    startRef.current = start
  }, [start])

  useEffect(() => {
    const kick = () => {
      if (manualCloseRef.current || backendClosedRef.current || !sessionIdRef.current) return
      const socket = socketRef.current
      if (socket?.readyState === WebSocket.OPEN) {
        // the socket may be dead after sleep; the watchdog closes it if this ping gets no answer
        if (!probeAtRef.current) {
          probeAtRef.current = Date.now()
          socket.send(JSON.stringify({ type: 'ping' }))
        }
        return
      }
      attemptRef.current = 0
      scheduleReconnect(sessionEpochRef.current, true)
    }
    const onVisible = () => { if (document.visibilityState === 'visible') kick() }
    window.addEventListener('online', kick)
    document.addEventListener('visibilitychange', onVisible)
    return () => {
      window.removeEventListener('online', kick)
      document.removeEventListener('visibilitychange', onVisible)
    }
  }, [scheduleReconnect])

  const sendInput = useCallback(async (input: string) => {
    if (socketRef.current?.readyState === WebSocket.OPEN) {
      socketRef.current.send(JSON.stringify({ type: 'input', data: input }))
      lastInputRef.current = Date.now()
      return
    }
    if (sessionIdRef.current && !backendClosedRef.current && !manualCloseRef.current) {
      if (pendingInputRef.current.length < MAX_PENDING_INPUT) pendingInputRef.current.push(input)
    }
  }, [])

  const handleTerminalKey = useCallback((event: KeyboardEvent) => {
    const payload = mapKeyToTerminalInput(event)
    if (!payload) return false
    event.preventDefault()
    void sendInput(payload)
    return true
  }, [sendInput])

  const updateTerminalSize = useCallback((cols: number, rows: number) => {
    const validCols = Number.isFinite(cols) && cols > 0 ? Math.floor(cols) : 120
    const validRows = Number.isFinite(rows) && rows > 0 ? Math.floor(rows) : 32
    const next = { cols: Math.max(20, Math.min(validCols, 500)), rows: Math.max(8, Math.min(validRows, 200)) }
    if (next.cols === terminalSizeRef.current.cols && next.rows === terminalSizeRef.current.rows) return
    terminalSizeRef.current = next
    if (socketRef.current?.readyState === WebSocket.OPEN) {
      socketRef.current.send(JSON.stringify({ type: 'resize', ...next }))
    }
  }, [])

  useEffect(() => {
    return () => {
      manualCloseRef.current = true
      clearTimers()
      cleanupSocket(true)
      // Detach cleanly without killing the backend session so refresh preserves it.
      sessionIdRef.current = null
    }
  }, [cleanupSocket, clearTimers])

  const setOutputListener = useCallback((listener: ((chunk: string) => void) | null) => {
    outputListenerRef.current = listener
  }, [])

  return {
    sessionId, starting, connected, reconnecting, closed, closedByUser, error,
    start, attach, sendInput, handleTerminalKey, updateTerminalSize, setOutputListener, close,
  }
}
