import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { EngineStatus, EngineAnalysis, StartEngineAnalysis, StopEngineAnalysis } from '../../wailsjs/go/main/App'
import type { engine } from '../../wailsjs/go/models'
import { errorMessage } from './study'

export function useEngineStatus(watch: boolean, readStatus = EngineStatus) {
  const [status, setStatus] = useState<engine.Status>()
  const [error, setError] = useState('')
  const accept = useCallback((next: engine.Status) => {
    setStatus((current) => {
      if (!current || current.revision < next.revision) return next
      if (current.revision > next.revision || next.kind === 'checking') return current
      if (current.kind === next.kind && current.message === next.message &&
        current.name === next.name && current.path === next.path) return current
      return next
    })
    setError('')
  }, [])

  useEffect(() => {
    if (!watch) return
    let active = true
    let pending = false
    let timer: ReturnType<typeof setTimeout>
    async function poll() {
      if (document.hidden || !active || pending) return
      pending = true
      let interval = 2500
      try {
        const next = await readStatus()
        if (next.kind === 'checking') interval = 600
        if (active) accept(next)
      } catch (error) {
        if (active) setError(errorMessage(error))
      }
      pending = false
      if (active && !document.hidden) timer = setTimeout(poll, interval)
    }
    const visibility = () => {
      clearTimeout(timer)
      if (!document.hidden) void poll()
    }
    document.addEventListener('visibilitychange', visibility)
    void poll()
    return () => {
      active = false
      clearTimeout(timer)
      document.removeEventListener('visibilitychange', visibility)
    }
  }, [accept, readStatus, watch])

  return { status, error, accept }
}

export type AnalysisEngine = 'Stockfish' | 'Patricia' | 'Lc0' | 'Maia'
type Position = { name: AnalysisEngine; fen: string; legalMoves: number; revision?: number }
type Flight = {
  position: Position
  id?: number
  intent?: 'stop' | 'cancel'
  timer?: ReturnType<typeof setTimeout>
}
type Snapshot = {
  state: string
  lines?: engine.Line[]
  message?: string
  cached?: boolean
  id?: number
}

export function usePositionAnalysis(fen: string, legalMoves: number, enabled: boolean, status: engine.Status | undefined, name: AnalysisEngine) {
  const [automatic, setAutomatic] = useState(true)
  const [snapshot, setSnapshot] = useState<{ position: Position; result: Snapshot }>()
  const flight = useRef<Flight | undefined>(undefined)
  const startQueue = useRef(Promise.resolve())
  const position = useMemo(() => ({ name, fen, legalMoves: enabled ? legalMoves : 0, revision: status?.revision }),
    [name, fen, legalMoves, enabled, status?.revision])

  const discard = useCallback((run: Flight) => {
    run.intent = 'cancel'
    clearTimeout(run.timer)
    if (run.id !== undefined) void StopEngineAnalysis(run.position.name, run.id, true).catch(() => {})
  }, [])

  const start = useCallback((position: Position) => {
    const { fen, legalMoves, revision } = position
    if (!legalMoves || revision === undefined) return
    if (flight.current) discard(flight.current)
    const run: Flight = { position }
    flight.current = run
    setSnapshot({ position, result: { state: 'queued' } })

    const fail = (error: unknown) => {
      if (flight.current === run && run.intent !== 'cancel') {
        setSnapshot({ position, result: { state: 'error', message: errorMessage(error) } })
      }
    }

    let lastSnapshot = ''
    async function poll(id: number) {
      try {
        const result = { ...await EngineAnalysis(position.name, id), id }
        if (flight.current !== run || run.intent === 'cancel') return
        const active = result.state === 'queued' || result.state === 'running' || result.state === 'stopping'
        if (!active || run.intent !== 'stop') {
          const serialized = JSON.stringify(result)
          if (serialized !== lastSnapshot) setSnapshot({ position, result })
          lastSnapshot = serialized
        }
        if (active) run.timer = setTimeout(() => void poll(id), 220)
      } catch (error) {
        fail(error)
      }
    }

    // Serialize acknowledgements. An older bridge call can never replace a
    // newer job, even if its position changed before it returned an ID.
    startQueue.current = startQueue.current.then(async () => {
      if (flight.current !== run || run.intent) return
      const id = await StartEngineAnalysis(position.name, fen, legalMoves, revision)
      run.id = id
      if (flight.current !== run || run.intent === 'cancel') {
        await StopEngineAnalysis(position.name, id, true)
        return
      }
      if (run.intent === 'stop') await StopEngineAnalysis(position.name, id, false)
      void poll(id)
    }).catch(fail)
  }, [discard])

  useEffect(() => () => {
    if (flight.current?.position !== position) return
    discard(flight.current)
    flight.current = undefined
  }, [discard, position])

  useEffect(() => {
    if (!automatic || !position.legalMoves || status?.kind !== 'ready') return
    const timer = setTimeout(() => {
      if (flight.current?.position !== position) start(position)
    }, 160)
    return () => clearTimeout(timer)
  }, [automatic, position, start, status?.kind])

  const result = snapshot?.position === position ? snapshot.result : undefined
  const busy = result?.state === 'queued' || result?.state === 'running' || result?.state === 'stopping'

  function stop(cancel: boolean) {
    const run = flight.current
    if (!run || run.position !== position) return
    if (cancel) {
      discard(run)
      setSnapshot({ position, result: { state: 'canceled' } })
      return
    }
    run.intent = 'stop'
    setSnapshot({ position, result: { ...result, state: 'stopping' } })
    if (run.id === undefined) {
      setSnapshot({ position, result: { ...result, state: 'stopped' } })
    } else {
      void StopEngineAnalysis(run.position.name, run.id, false).catch((error: unknown) => {
        if (flight.current === run && run.intent === 'stop') {
          setSnapshot({ position, result: { ...result, state: 'error', message: errorMessage(error) } })
        }
      })
    }
  }

  function changeAutomatic(on: boolean) {
    if (on && !busy && result?.state !== 'complete' && flight.current?.position === position) {
      discard(flight.current)
      flight.current = undefined
    }
    setAutomatic(on)
  }

  return { automatic, busy, result, setAutomatic: changeAutomatic, start: () => start(position), stop }
}
