import { useEffect, useState, type FormEvent } from 'react'
import { CoachConfig, CoachModels, SaveCoachConfig } from '../wailsjs/go/main/App'
import type { coach } from '../wailsjs/go/models'
import { errorMessage } from './chess/study'

export function CoachSettings() {
  const [config, setConfig] = useState<coach.Config>({
    endpoint: 'http://127.0.0.1:1234/v1', model: '', level: 'Beginner',
    context: 'Full', length: 'Detailed', temperature: 0, useProfile: true,
  })
  const [models, setModels] = useState<string[]>([])
  const [status, setStatus] = useState('')
  const [busy, setBusy] = useState(false)
  useEffect(() => {
    let current = true
    void CoachConfig().then((value) => { if (current) setConfig(value) }).catch((error: unknown) => {
      if (current) setStatus(errorMessage(error))
    })
    return () => { current = false }
  }, [])

  async function run(operation: () => Promise<void>) {
    setBusy(true)
    setStatus('')
    try { await operation() } catch (error) { setStatus(errorMessage(error)) }
    finally { setBusy(false) }
  }

  function save(event: FormEvent) {
    event.preventDefault()
    void run(async () => { setConfig(await SaveCoachConfig(config)); setStatus('LM Studio settings saved.') })
  }

  return (
    <section className="panel engine-panel" aria-label="LM Studio settings">
      <h2>LM Studio</h2>
      <p className="engine-summary">Ask guided questions after comparing candidates or reviewing a played move in Analysis Lab.</p>
      <form className="engine-form" onSubmit={save}>
        <label>Local API endpoint<input value={config.endpoint} onChange={(event) => setConfig({ ...config, endpoint: event.target.value })} /></label>
        <label>Model<input list="coach-models" value={config.model} onChange={(event) => setConfig({ ...config, model: event.target.value })} /></label>
        <datalist id="coach-models">{models.map((name) => <option key={name} value={name} />)}</datalist>
        <label>Experience<select value={config.level} onChange={(event) => setConfig({ ...config, level: event.target.value })}>
          {['Beginner', 'Intermediate', 'Advanced'].map((level) => <option key={level}>{level}</option>)}
        </select></label>
        <div className="engine-fields">
          <label>Context<select value={config.context} onChange={(event) => setConfig({ ...config, context: event.target.value })}>
            <option>Focused</option><option>Full</option>
          </select></label>
          <label>Response length<select value={config.length} onChange={(event) => setConfig({ ...config, length: event.target.value })}>
            <option>Brief</option><option>Detailed</option>
          </select></label>
          <label>Temperature<input type="number" required min={0} max={1} step={0.1} value={config.temperature}
            onChange={(event) => setConfig({ ...config, temperature: event.target.valueAsNumber })} /></label>
        </div>
        <label><span><input type="checkbox" checked={config.useProfile}
          onChange={(event) => setConfig({ ...config, useProfile: event.target.checked })} /> Use recurring priorities from my player profile</span></label>
        <div className="engine-actions">
          <button type="button" className="chess-button" disabled={busy} onClick={() => void run(async () => {
            const found = await CoachModels(config)
            setModels(found ?? [])
            setStatus(found?.length ? 'Select a model from the Model field.' : 'LM Studio returned no models.')
          })}>Find models</button>
          <button type="submit" className="chess-button primary" disabled={busy}>Save</button>
        </div>
      </form>
      {status && <p className="engine-summary" role="status">{status}</p>}
    </section>
  )
}
