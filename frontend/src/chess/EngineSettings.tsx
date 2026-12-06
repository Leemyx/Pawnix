import { useState, type FormEvent } from 'react'
import { Cpu } from 'lucide-react'
import { PickLc0, PickLc0Weights, PickPatricia, PickStockfish, SaveEngineConfig, SaveLc0Config, SaveMaiaConfig, SavePatriciaConfig } from '../../wailsjs/go/main/App'
import type { engine } from '../../wailsjs/go/models'
import { errorMessage } from './study'

const fields = [
  { key: 'threads', label: 'Threads', choices: Array.from({ length: 12 }, (_, i) => i + 1) },
  { key: 'hash', label: 'Hash (MiB)', choices: [16, 32, 64, 128, 256, 512, 1024, 2048] },
  { key: 'depth', label: 'Depth (1–40)', choices: Array.from({ length: 40 }, (_, i) => i + 1) },
  { key: 'multiPV', label: 'MultiPV', choices: [1, 2, 3, 4, 5] },
  { key: 'timeMS', label: 'Time limit', choices: [250, 500, 1000, 1500, 2500, 5000, 10000, 15000, 20000, 30000, 60000, 120000] },
] as const

type Name = 'Stockfish' | 'Patricia' | 'Lc0' | 'Maia'
const pickers = { Stockfish: PickStockfish, Patricia: PickPatricia, Lc0: PickLc0, Maia: PickLc0 }
const saves = { Stockfish: SaveEngineConfig, Patricia: SavePatriciaConfig, Lc0: SaveLc0Config, Maia: SaveMaiaConfig }
const descriptions = { Stockfish: 'Local position analysis', Patricia: 'Attacking move candidates',
  Lc0: 'Positional move candidates', Maia: 'Human move prediction' }
const stockfishProfileLabels: Record<string, string> = { "Battery Saver": "Fast", Balanced: "Balanced", "Maximum Performance": "Deep" }
const stockfishProfiles: Record<string, string> = {
  'Battery Saver': 'Starts with one thread and shorter searches. Short searches may miss deeper moves.',
  Balanced: 'Uses moderate search limits for everyday analysis.',
  'Maximum Performance': 'Starts with deeper searches and higher resource limits. Designed for plugged-in use.',
}

function EngineForm({ name, status, onSave }: { name: Name; status: engine.Status; onSave: (status: engine.Status) => void }) {
  const isMaia = name === 'Maia'
  const usesWeights = name === 'Lc0' || isMaia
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
      <label htmlFor={pathID}>{isMaia ? 'Lc0 executable path' : 'Executable path'}</label>
      <div className="engine-path">
        <input id={pathID} value={draft.path} placeholder={'Auto-detect ' + (isMaia ? 'Lc0' : name)}
          onChange={(event) => setDraft({ ...draft, path: event.target.value })} />
        <button type="button" className="chess-button" onClick={() => void browse('path')}>Browse…</button>
        {draft.path && <button type="button" className="chess-button" onClick={() => setDraft({ ...draft, path: '' })}>Auto-detect</button>}
      </div>
      {name === 'Stockfish' && <label>Syzygy tablebase folder
        <input value={draft.tablebases} placeholder="Optional local folder"
          onChange={(event) => setDraft({ ...draft, tablebases: event.target.value })} />
      </label>}
      {isMaia && <label>Target Lichess rating
        <select value={draft.rating} onChange={(event) => setDraft({ ...draft, rating: Number(event.target.value), weights: '' })}>
          {Array.from({ length: 9 }, (_, index) => 1100 + index * 100).map((rating) => <option key={rating}>{rating}</option>)}
        </select>
      </label>}
      {usesWeights && <>
        <label htmlFor={pathID + '-weights'}>Network weights</label>
        <div className="engine-path">
          <input id={pathID + '-weights'} value={draft.weights}
            placeholder={isMaia ? 'Auto-detect maia-' + draft.rating + '.pb.gz' : 'Auto-detect next to Lc0'}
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
            if (preset) setDraft({ ...preset, path: draft.path, weights: draft.weights, backend: draft.backend,
              rating: draft.rating, tablebases: draft.tablebases })
          }}>
            {status.profiles.map((profile) => <option key={profile.profile} value={profile.profile}>{name === 'Stockfish' ? stockfishProfileLabels[profile.profile] ?? profile.profile : profile.profile}</option>)}
          </select>
        </label>
        {fields.filter(({ key }) => (!usesWeights || key !== 'hash') && (!isMaia || (key !== 'depth' && key !== 'multiPV'))).map(({ key, label, choices }) => (
          <label key={key}>{label}
            <select value={draft[key]} onChange={(event) => setDraft({ ...draft, [key]: Number(event.target.value) })}>
              {[...new Set<number>([...choices, draft[key]])].sort((a, b) => a - b).map((value) =>
                <option key={value} value={value}>{key === 'timeMS' ? value / 1000 + ' s' : value}</option>)}
            </select>
          </label>
        ))}
      </div>
      {name === 'Stockfish' && <p className="engine-summary">{stockfishProfiles[draft.profile]}</p>}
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
        <div><h2 id={headingID}>{name} engine</h2><p>{descriptions[name]}</p></div>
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
