import { useState, type FormEvent } from 'react'
import { Cpu } from 'lucide-react'
import { PickStockfish, SaveEngineConfig } from '../../wailsjs/go/main/App'
import type { engine } from '../../wailsjs/go/models'
import { errorMessage } from './study'

const fields = [
  { key: 'threads', label: 'Threads', min: 1, max: 12 },
  { key: 'hash', label: 'Hash (MiB)', min: 16, max: 2048 },
  { key: 'depth', label: 'Depth', min: 1, max: 40 },
  { key: 'multiPV', label: 'MultiPV', min: 1, max: 5 },
  { key: 'timeMS', label: 'Time limit (ms)', min: 250, max: 120000 },
] as const

function EngineForm({ status, onSave }: { status: engine.Status; onSave: (status: engine.Status) => void }) {
  const [draft, setDraft] = useState(status.config)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function browse() {
    setError('')
    try {
      const path = await PickStockfish()
      if (path) setDraft((draft) => ({ ...draft, path }))
    } catch (error) {
      setError(errorMessage(error))
    }
  }

  async function save(event: FormEvent) {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      onSave(await SaveEngineConfig(draft))
    } catch (error) {
      setError(errorMessage(error))
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="engine-form" onSubmit={(event) => void save(event)}>
      <label htmlFor="stockfish-path">Executable path</label>
      <div className="engine-path">
        <input id="stockfish-path" value={draft.path} placeholder="Auto-detect Stockfish"
          onChange={(event) => setDraft({ ...draft, path: event.target.value })} />
        <button type="button" className="chess-button" onClick={() => void browse()}>Browse…</button>
        {draft.path && <button type="button" className="chess-button" onClick={() => setDraft({ ...draft, path: '' })}>Auto-detect</button>}
      </div>
      <div className="engine-fields">
        <label>Profile
          <select value={draft.profile} onChange={(event) => {
            const preset = status.profiles.find((profile) => profile.profile === event.target.value)
            if (preset) setDraft({ ...preset, path: draft.path })
          }}>
            {status.profiles.map((profile) => <option key={profile.profile}>{profile.profile}</option>)}
          </select>
        </label>
        {fields.map(({ key, label, min, max }) => (
          <label key={key}>{label}
            <input type="number" required value={Number.isNaN(draft[key]) ? '' : draft[key]} min={min} max={max}
              onChange={(event) => setDraft({ ...draft, [key]: event.target.valueAsNumber })} />
          </label>
        ))}
      </div>
      <div className="engine-actions">
        <button type="submit" className="chess-button primary" disabled={busy || status.kind === 'checking'}>Save &amp; check</button>
      </div>
      {error && <p className="chess-message error" role="alert">{error}</p>}
    </form>
  )
}

export function EngineSettings({ status, error, onSave }: {
  status?: engine.Status
  error: string
  onSave: (status: engine.Status) => void
}) {
  const kind = status?.kind ?? 'checking'
  const label = { checking: 'Checking Stockfish…', ready: 'Engine ready', missing: 'Engine not found', error: 'Engine unavailable' }[kind]
  return (
    <section className="panel" aria-labelledby="engine-settings-heading">
      <header className="panel-header flex items-center">
        <span className="tile-icon"><Cpu size={18} aria-hidden="true" /></span>
        <div><h2 id="engine-settings-heading">Stockfish engine</h2><p>Local position analysis</p></div>
      </header>
      <div className="engine-settings-status" role="status">
        <span className={'status-label flex items-center ' + (error || kind === 'missing' || kind === 'error' ? 'error' : kind)}>
          <span aria-hidden="true" />{error ? 'Engine status unavailable' : label}
        </span>
        {status?.name && <span>{status.name}</span>}
        {status?.path && <span className="engine-resolved-path">{status.path}</span>}
        {(error || status?.message) && <p className="chess-message error">{error || status?.message}</p>}
      </div>
      {status && <EngineForm key={status.revision} status={status} onSave={onSave} />}
    </section>
  )
}
