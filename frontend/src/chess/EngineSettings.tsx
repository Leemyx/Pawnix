import { useState, type FormEvent } from 'react'
import { Cpu } from 'lucide-react'
import { PickLc0, PickLc0Weights, PickPatricia, PickStockfish, SaveEngineConfig, SaveLc0Config, SavePatriciaConfig } from '../../wailsjs/go/main/App'
import type { engine } from '../../wailsjs/go/models'
import { errorMessage } from './study'

const fields = [
  { key: 'threads', label: 'Threads', min: 1, max: 12 },
  { key: 'hash', label: 'Hash (MiB)', min: 16, max: 2048 },
  { key: 'depth', label: 'Depth', min: 1, max: 40 },
  { key: 'multiPV', label: 'MultiPV', min: 1, max: 5 },
  { key: 'timeMS', label: 'Time limit (ms)', min: 250, max: 120000 },
] as const

type Name = 'Stockfish' | 'Patricia' | 'Lc0'
const pickers = { Stockfish: PickStockfish, Patricia: PickPatricia, Lc0: PickLc0 }
const saves = { Stockfish: SaveEngineConfig, Patricia: SavePatriciaConfig, Lc0: SaveLc0Config }

function EngineForm({ name, status, onSave }: { name: Name; status: engine.Status; onSave: (status: engine.Status) => void }) {
  const isLc0 = name === 'Lc0'
  const pathID = name.toLowerCase() + '-path'
  const [draft, setDraft] = useState(status.config)
  const [enabled, setEnabled] = useState(status.kind !== 'disabled')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function browse(field: 'path' | 'weights') {
    setError('')
    try {
      const path = await (field === 'path' ? pickers[name]() : PickLc0Weights())
      if (path) setDraft((draft) => ({ ...draft, [field]: path }))
    } catch (error) {
      setError(errorMessage(error))
    }
  }

  async function save(event: FormEvent) {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      onSave(await saves[name](draft, enabled))
    } catch (error) {
      setError(errorMessage(error))
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="engine-form" onSubmit={(event) => void save(event)}>
      {name !== 'Stockfish' && <label className="engine-enable">
        <input type="checkbox" checked={enabled} onChange={(event) => setEnabled(event.target.checked)} />
        Enable {name}
      </label>}
      <label htmlFor={pathID}>Executable path</label>
      <div className="engine-path">
        <input id={pathID} value={draft.path} placeholder={'Auto-detect ' + name}
          onChange={(event) => setDraft({ ...draft, path: event.target.value })} />
        <button type="button" className="chess-button" onClick={() => void browse('path')}>Browse…</button>
        {draft.path && <button type="button" className="chess-button" onClick={() => setDraft({ ...draft, path: '' })}>Auto-detect</button>}
      </div>
      {isLc0 && <>
        <label htmlFor="lc0-weights">Network weights</label>
        <div className="engine-path">
          <input id="lc0-weights" value={draft.weights} placeholder="Auto-detect next to Lc0"
            onChange={(event) => setDraft({ ...draft, weights: event.target.value })} />
          <button type="button" className="chess-button" onClick={() => void browse('weights')}>Browse…</button>
        </div>
        <label>Backend
          <select value={draft.backend} onChange={(event) => setDraft({ ...draft, backend: event.target.value })}>
            <option value="blas">CPU · BLAS</option>
            <option value="eigen">CPU · Eigen</option>
            <option value="cuda-auto">NVIDIA · CUDA</option>
            <option value="onnx-dml">GPU · ONNX DirectML</option>
          </select>
        </label>
      </>}
      <div className="engine-fields">
        <label>Profile
          <select value={draft.profile} onChange={(event) => {
            const preset = status.profiles.find((profile) => profile.profile === event.target.value)
            if (preset) setDraft({ ...preset, path: draft.path, weights: draft.weights, backend: draft.backend })
          }}>
            {status.profiles.map((profile) => <option key={profile.profile}>{profile.profile}</option>)}
          </select>
        </label>
        {fields.filter(({ key }) => !isLc0 || key !== 'hash').map(({ key, label, min, max }) => (
          <label key={key}>{label}
            <input type="number" required value={Number.isNaN(draft[key]) ? '' : draft[key]} min={min} max={max}
              onChange={(event) => setDraft({ ...draft, [key]: event.target.valueAsNumber })} />
          </label>
        ))}
      </div>
      <div className="engine-actions">
        <button type="submit" className="chess-button primary" disabled={busy || (enabled && status.kind === 'checking')}>
          {enabled ? 'Save & check' : 'Save'}
        </button>
      </div>
      {error && <p className="chess-message error" role="alert">{error}</p>}
    </form>
  )
}

export function EngineSettings({ name = 'Stockfish', status, error, onSave }: {
  name?: Name
  status?: engine.Status
  error: string
  onSave: (status: engine.Status) => void
}) {
  const kind = status?.kind ?? 'checking'
  const headingID = name.toLowerCase() + '-settings-heading'
  const label = { checking: 'Checking ' + name + '…', ready: 'Engine ready', missing: 'Engine not found',
    error: 'Engine unavailable', disabled: 'Engine disabled' }[kind]
  return (
    <section className="panel" aria-labelledby={headingID}>
      <header className="panel-header flex items-center">
        <span className="tile-icon"><Cpu size={18} aria-hidden="true" /></span>
        <div><h2 id={headingID}>{name} engine</h2><p>{name === 'Patricia' ? 'Attacking move candidates' : name === 'Lc0' ? 'Positional move candidates' : 'Local position analysis'}</p></div>
      </header>
      <div className="engine-settings-status" role="status">
        <span className={'status-label flex items-center ' + (error || kind === 'missing' || kind === 'error' ? 'error' : kind)}>
          <span aria-hidden="true" />{error ? 'Engine status unavailable' : label}
        </span>
        {status?.name && <span>{status.name}</span>}
        {status?.path && <span className="engine-resolved-path">{status.path}</span>}
        {(error || status?.message) && <p className="chess-message error">{error || status?.message}</p>}
      </div>
      {status && <EngineForm key={status.revision} name={name} status={status} onSave={onSave} />}
    </section>
  )
}
