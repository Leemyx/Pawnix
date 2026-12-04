import { useEffect, useState } from 'react'
import { Cpu, Paintbrush, MousePointer2 } from 'lucide-react'
import { BrilliancePreferences, SaveBrilliancePreferences } from '../wailsjs/go/main/App'
import type { main } from '../wailsjs/go/models'
import { usePreferences } from './preferencesContext'
import { boardThemes, defaultPreferences, workspaceThemes, type Preferences } from './preferences'
import { MoveBoard } from './chess/MoveBoard'
import { DEFAULT_POSITION } from 'chess.js'
import { errorMessage } from './chess/study'
import { languages, languageNames, message, type Language } from './localization'

const labels = { graphite: 'Graphite violet', midnight: 'Midnight blue', light: 'Light', violet: 'Violet', walnut: 'Walnut', slate: 'Slate', jade: 'Jade' }

export function LanguageSelect() {
  const { preferences, update } = usePreferences()
  return <label>{message(preferences.language, 'language')}
    <select value={preferences.language} onChange={(event) => update({ language: event.target.value as Language })}>
      {languages.map((language) => <option key={language} value={language} lang={language}>{languageNames[language]}</option>)}
    </select>
  </label>
}

export function AppearanceSettings() {
  const { preferences, update } = usePreferences()
  return <section className="panel engine-panel">
    <header className="panel-header flex items-center">
      <span className="tile-icon"><Paintbrush size={18} aria-hidden="true" /></span><h2>{message(preferences.language, 'appearance')}</h2>
    </header>
    <div className="appearance-controls engine-form">
      <LanguageSelect />
      <p>{message(preferences.language, 'languageHelp')}</p>
      <div className="engine-fields">
        <label>App theme<select value={preferences.workspace} onChange={(event) => update({ workspace: event.target.value as Preferences['workspace'] })}>
          {workspaceThemes.map((theme) => <option key={theme} value={theme}>{labels[theme]}</option>)}
        </select></label>
        <label>Board theme<select value={preferences.board} onChange={(event) => update({ board: event.target.value as Preferences['board'] })}>
          {boardThemes.map((theme) => <option key={theme} value={theme}>{labels[theme]}</option>)}
        </select></label>
      </div>
      <label className="engine-enable"><input type="checkbox" checked={preferences.coordinates}
        onChange={(event) => update({ coordinates: event.target.checked })} /> Board coordinates</label>
      <label className="engine-enable"><input type="checkbox" checked={preferences.animations}
        onChange={(event) => update({ animations: event.target.checked })} /> Move animations</label>
      <label className="engine-enable"><input type="checkbox" checked={preferences.moveClassifications}
        onChange={(event) => update({ moveClassifications: event.target.checked })} /> Move classification indicators</label>
      <label className="engine-enable"><input type="checkbox" checked={preferences.boardClassifications} disabled={!preferences.moveClassifications}
        onChange={(event) => update({ boardClassifications: event.target.checked })} /> Show classifications on the board</label>
      <label className="engine-enable"><input type="checkbox" checked={preferences.historyClassifications} disabled={!preferences.moveClassifications}
        onChange={(event) => update({ historyClassifications: event.target.checked })} /> Show classifications in move history</label>
      <label className="engine-enable"><input type="checkbox" checked={preferences.classificationAnimations}
        disabled={!preferences.moveClassifications || !preferences.animations}
        onChange={(event) => update({ classificationAnimations: event.target.checked })} /> Animate board classifications</label>
      <div className="appearance-preview" aria-label="Board theme preview">
        <MoveBoard fen={DEFAULT_POSITION} orientation="w" enabled={false} onMove={() => {}} />
      </div>
      <div className="engine-actions"><button type="button" className="chess-button" onClick={() => update({
        workspace: defaultPreferences.workspace, board: defaultPreferences.board, coordinates: true, animations: true,
        moveClassifications: true, boardClassifications: true, historyClassifications: true, classificationAnimations: true,
      })}>Restore appearance defaults</button></div>
    </div>
  </section>
}

export function OfflineSettings() {
  const { preferences, update } = usePreferences()
  return <section className="panel engine-panel">
    <header className="panel-header flex items-center">
      <span className="tile-icon"><MousePointer2 size={18} aria-hidden="true" /></span><h2>Offline play</h2>
    </header>
    <div className="engine-form">
      <label className="engine-enable"><input type="checkbox" checked={preferences.premove}
        onChange={(event) => update({ premove: event.target.checked })} /> Allow premoves</label>
    </div>
    <p>Queue one move while Stockfish is thinking. It plays automatically if legal after Stockfish replies.</p>
  </section>
}

const brillianceDefaults: main.BrillianceSettings = { investmentCP: 150, nearBestCP: 35, rating: 1400, experience: 0 }

export function AlgorithmSettings() {
  const [settings, setSettings] = useState(brillianceDefaults)
  const [busy, setBusy] = useState(true)
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  useEffect(() => {
    let active = true
    void BrilliancePreferences().then((value) => { if (active) setSettings(value) }).catch((cause: unknown) => {
      if (active) setError(errorMessage(cause))
    }).finally(() => { if (active) setBusy(false) })
    return () => { active = false }
  }, [])
  async function save(next: main.BrillianceSettings) {
    setBusy(true)
    setNotice('')
    setError('')
    try {
      await SaveBrilliancePreferences(next)
      setSettings(next)
      setNotice('Saved for new analyses.')
    } catch (cause) { setError(errorMessage(cause)) }
    finally { setBusy(false) }
  }
  return <section className="panel engine-panel">
    <header className="panel-header flex items-center">
      <span className="tile-icon"><Cpu size={18} aria-hidden="true" /></span><h2>Brilliance detection</h2>
    </header>
    <p>Set the evidence threshold and player level for new Stockfish reviews and comparisons.</p>
    <form className="engine-form" onSubmit={(event) => { event.preventDefault(); void save(settings) }}>
      <div className="engine-fields">
        <label>Minimum sacrifice (cp)<select value={settings.investmentCP} disabled={busy}
          onChange={(event) => setSettings({ ...settings, investmentCP: Number(event.target.value) })}>
          {[100, 150, 200, 250, 300].map((value) => <option key={value}>{value}</option>)}
        </select></label>
        <label>Maximum loss vs best (cp)<select value={settings.nearBestCP} disabled={busy}
          onChange={(event) => setSettings({ ...settings, nearBestCP: Number(event.target.value) })}>
          {[15, 25, 35, 50].map((value) => <option key={value}>{value}</option>)}
        </select></label>
        <label>Estimated rating<select value={settings.rating} disabled={busy}
          onChange={(event) => setSettings({ ...settings, rating: Number(event.target.value) })}>
          {Array.from({ length: 10 }, (_, index) => 800 + index * 200).map((value) => <option key={value}>{value}</option>)}
        </select></label>
        <label>Experience<select value={settings.experience} disabled={busy}
          onChange={(event) => setSettings({ ...settings, experience: Number(event.target.value) })}>
          {['Learning', 'Club', 'Advanced'].map((value, index) => <option value={index} key={value}>{value}</option>)}
        </select></label>
      </div>
      <div className="engine-actions">
        <button className="chess-button primary" disabled={busy}>Save preferences</button>
        <button type="button" className="chess-button" disabled={busy} onClick={() => void save(brillianceDefaults)}>Restore defaults</button>
      </div>
      {notice && <p role="status">{notice}</p>}
      {error && <p className="chess-message error" role="alert">{error}</p>}
    </form>
  </section>
}
