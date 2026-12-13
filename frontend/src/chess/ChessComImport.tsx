import { useEffect, useRef, useState } from 'react'
import { ImportChessCom } from '../../wailsjs/go/main/App'
import { importMessage } from './library'
import { message as translate } from '../localization'
import { usePreferences } from '../preferencesContext'
import { errorMessage } from './study'

const preferenceKey = 'chess-nexus.pubapi'
const interval = 12 * 60 * 60 * 1000
const defaults = { username: '', contact: '', limit: 50, automatic: false }

function readPreferences() {
  try {
    return { ...defaults, ...JSON.parse(localStorage.getItem(preferenceKey) ?? '{}') } as typeof defaults
  } catch {
    return defaults
  }
}

export function useChessComSync(allowLegacyTimer = true) {
  const [settings, setSettings] = useState(readPreferences)
  const [revision, setRevision] = useState(0)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const running = useRef(false)

  function sync(next: typeof defaults) {
    if (running.current) return
    running.current = true
    setBusy(true)
    setError('')
    setMessage('')
    void ImportChessCom(next.username, next.contact, next.limit).then((result) => {
      setMessage(importMessage(result) || 'No eligible completed games found.')
      if (result.added) setRevision((value) => value + 1)
    }).catch((cause: unknown) => setError(errorMessage(cause))).finally(() => {
      running.current = false
      setBusy(false)
    })
  }

  useEffect(() => {
    localStorage.setItem(preferenceKey, JSON.stringify(settings))
    if (!allowLegacyTimer || !settings.automatic || !settings.username) return
    const timer = window.setInterval(() => sync(settings), interval)
    return () => window.clearInterval(timer)
  }, [settings, allowLegacyTimer])

  return { settings, setSettings, revision, message, error, busy, sync }
}

export function ChessComImport({ state }: { state: ReturnType<typeof useChessComSync> }) {
  const { preferences: { language } } = usePreferences()
  const [draft, setDraft] = useState(state.settings)

  return (
    <details className="pubapi-import">
      <summary>Chess.com · {translate(language, 'historyRecent')}</summary>
      <form onSubmit={(event) => {
        event.preventDefault()
        state.setSettings(draft)
        state.sync(draft)
      }}>
        <label>Username <input className="chess-field" required maxLength={50} pattern="[A-Za-z0-9_\-]+" value={draft.username}
          onChange={(event) => setDraft({ ...draft, username: event.target.value })} /></label>
        <label>Recent games <input className="chess-field" type="number" min={1} max={500} required list="pubapi-counts"
          value={Number.isNaN(draft.limit) ? '' : draft.limit} onChange={(event) => setDraft({ ...draft, limit: event.target.valueAsNumber })} />
          <datalist id="pubapi-counts"><option value={20} /><option value={50} /><option value={100} /></datalist>
        </label>
        <label>API contact (optional) <input className="chess-field" maxLength={200} value={draft.contact}
          onChange={(event) => setDraft({ ...draft, contact: event.target.value })} /></label>
        <label><input type="checkbox" checked={draft.automatic}
          onChange={(event) => setDraft({ ...draft, automatic: event.target.checked })} /> Sync every 12 hours while open</label>
        <button className="chess-button primary" disabled={state.busy}>{translate(language, state.busy ? 'historyWorking' : 'historyRecent')}</button>
      </form>
      <small>Pawnix is an independent app. Chess.com provides the public game archives.</small>
      {state.message && <p className="chess-message success" role="status">{state.message}</p>}
      {state.error && <p className="chess-message error" role="alert">{state.error}</p>}
    </details>
  )
}
