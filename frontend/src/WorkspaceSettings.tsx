import { useEffect, useState } from 'react'
import { Cpu, Paintbrush, MousePointer2 } from 'lucide-react'
import { BrilliancePreferences, SaveBrilliancePreferences } from '../wailsjs/go/main/App'
import { main } from '../wailsjs/go/models'
import { usePreferences } from './preferencesContext'
import { boardThemes, defaultPreferences, pieceThemes, workspaceThemes, type Preferences } from './preferences'
import { MoveBoard } from './chess/MoveBoard'
import { DEFAULT_POSITION } from 'chess.js'
import { errorMessage } from './chess/study'
import { languages, languageNames, message, type Language, type Message } from './localization'

const themeLabels = {
  graphite: 'themeGraphite', midnight: 'themeMidnight', light: 'themeLight',
  violet: 'themeViolet', walnut: 'themeWalnut', slate: 'themeSlate', jade: 'themeJade',
} as const
const pieceThemeNames = { kaneo: 'Kaneo', chessnut: 'Chessnut' } as const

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
  const t = (key: Message) => message(preferences.language, key)
  return <section className="panel engine-panel">
    <header className="panel-header flex items-center">
      <span className="tile-icon"><Paintbrush size={18} aria-hidden="true" /></span><h2>{message(preferences.language, 'appearance')}</h2>
    </header>
    <div className="appearance-controls engine-form">
      <LanguageSelect />
      <p>{message(preferences.language, 'languageHelp')}</p>
      <div className="engine-fields">
        <label>{t('appTheme')}<select value={preferences.workspace} onChange={(event) => update({ workspace: event.target.value as Preferences['workspace'] })}>
          {workspaceThemes.map((theme) => <option key={theme} value={theme}>{t(themeLabels[theme])}</option>)}
        </select></label>
        <label>{t('boardTheme')}<select value={preferences.board} onChange={(event) => update({ board: event.target.value as Preferences['board'] })}>
          {boardThemes.map((theme) => <option key={theme} value={theme}>{t(themeLabels[theme])}</option>)}
        </select></label>
        <label>{t('pieceTheme')}<select value={preferences.pieceTheme} onChange={(event) => update({ pieceTheme: event.target.value as Preferences['pieceTheme'] })}>
          {pieceThemes.map((theme) => <option key={theme} value={theme}>{pieceThemeNames[theme]}</option>)}
        </select></label>
      </div>
      <div className="appearance-preview" role="group" aria-label={t('boardThemePreview')}>
        <MoveBoard fen={DEFAULT_POSITION} orientation="w" enabled={false} onMove={() => {}} />
      </div>
      <label className="engine-enable"><input type="checkbox" checked={preferences.coordinates}
        onChange={(event) => update({ coordinates: event.target.checked })} /> {t('boardCoordinates')}</label>
      <label className="engine-enable"><input type="checkbox" checked={preferences.animations}
        onChange={(event) => update({ animations: event.target.checked })} /> {t('moveAnimations')}</label>
      <label className="engine-enable"><input type="checkbox" checked={preferences.moveClassifications}
        onChange={(event) => update({ moveClassifications: event.target.checked })} /> {t('showMoveGrades')}</label>
      <label className="engine-enable"><input type="checkbox" checked={preferences.boardClassifications} disabled={!preferences.moveClassifications}
        onChange={(event) => update({ boardClassifications: event.target.checked })} /> {t('showBoardGrades')}</label>
      <label className="engine-enable"><input type="checkbox" checked={preferences.historyClassifications} disabled={!preferences.moveClassifications}
        onChange={(event) => update({ historyClassifications: event.target.checked })} /> {t('showHistoryGrades')}</label>
      <label className="engine-enable">{t('animateBoardGrades')}
        <select className="chess-field" value={preferences.classificationAnimationMode}
          disabled={!preferences.moveClassifications || !preferences.animations}
          onChange={(event) => {
            const mode = event.target.value
            if (mode === 'off' || mode === 'minimal' || mode === 'full') update({ classificationAnimationMode: mode, classificationAnimations: mode !== 'off' })
          }}>
          <option value="off">Off</option><option value="minimal">Minimal</option><option value="full">Full</option>
        </select>
      </label>
      <div className="engine-actions"><button type="button" className="chess-button" onClick={() => update({
        workspace: defaultPreferences.workspace, board: defaultPreferences.board, pieceTheme: defaultPreferences.pieceTheme, coordinates: true, animations: true,
        moveClassifications: true, boardClassifications: true, historyClassifications: true, classificationAnimations: true, classificationAnimationMode: "full",
      })}>{t('restoreAppearance')}</button></div>
    </div>
  </section>
}

export function OfflineSettings() {
  const { preferences, update } = usePreferences()
  const t = (key: Message) => message(preferences.language, key)
  return <section className="panel engine-panel">
    <header className="panel-header flex items-center">
      <span className="tile-icon"><MousePointer2 size={18} aria-hidden="true" /></span><h2>{t('offlinePlaySettings')}</h2>
    </header>
    <div className="engine-form">
      <label className="engine-enable"><input type="checkbox" checked={preferences.liveClassifications}
        onChange={(event) => update({ liveClassifications: event.target.checked })} /> {t('liveGrades')}</label>
      <label className="engine-enable"><input type="checkbox" checked={preferences.premove}
        onChange={(event) => update({ premove: event.target.checked })} /> {t('allowPremoves')}</label>
    </div>
    <p>{t('premoveHelp')}</p>
  </section>
}

const expectedPointDefaults = { Excellent: .02, Good: .05, Inaccuracy: .10, Mistake: .20 }
type BrillianceDraft = Omit<main.BrillianceSettings, "convertValues">
const brillianceDefaults: BrillianceDraft = {
  gradingModel: 'win-percent', investmentCP: 150, nearBestCP: 35, rating: 1400, experience: 0, expectedPoints: expectedPointDefaults,
}

export function AlgorithmSettings() {
  const { preferences: { language } } = usePreferences()
  const t = (key: Message) => message(language, key)
  const formatNumber = new Intl.NumberFormat(language)
  const [settings, setSettings] = useState(brillianceDefaults)
  const [busy, setBusy] = useState(true)
  const [saved, setSaved] = useState(false)
  const [error, setError] = useState('')
  useEffect(() => {
    let active = true
    void BrilliancePreferences().then((value) => { if (active) setSettings({ ...value, gradingModel: value.gradingModel || 'win-percent', expectedPoints: value.expectedPoints?.Excellent ? value.expectedPoints : expectedPointDefaults }) }).catch((cause: unknown) => {
      if (active) setError(errorMessage(cause))
    }).finally(() => { if (active) setBusy(false) })
    return () => { active = false }
  }, [])
  async function save(next: BrillianceDraft) {
    setBusy(true)
    setSaved(false)
    setError('')
    try {
      await SaveBrilliancePreferences(new main.BrillianceSettings(next))
      setSettings(next)
      setSaved(true)
    } catch (cause) { setError(errorMessage(cause)) }
    finally { setBusy(false) }
  }
  return <section className="panel engine-panel">
    <header className="panel-header flex items-center">
      <span className="tile-icon"><Cpu size={18} aria-hidden="true" /></span><h2>{t('brillianceDetection')}</h2>
    </header>
    <p>{t('brillianceHelp')}</p>
    <form className="engine-form" onSubmit={(event) => { event.preventDefault(); void save(settings) }}>
      <label>Move grading model<select value={settings.gradingModel} disabled={busy}
        onChange={(event) => setSettings({ ...settings, gradingModel: event.target.value })}>
        <option value="win-percent">Win% (centipawn conversion)</option>
        <option value="stockfish-wdl">Stockfish WDL (experimental)</option>
      </select></label>
      <div className="engine-fields">
        <label>{t('brillianceSacrifice')}<select value={settings.investmentCP} disabled={busy}
          onChange={(event) => setSettings({ ...settings, investmentCP: Number(event.target.value) })}>
          {[100, 150, 200, 250, 300].map((value) => <option key={value}>{value}</option>)}
        </select></label>
        <label>{t('brillianceLoss')}<select value={settings.nearBestCP} disabled={busy}
          onChange={(event) => setSettings({ ...settings, nearBestCP: Number(event.target.value) })}>
          {[15, 25, 35, 50].map((value) => <option key={value}>{value}</option>)}
        </select></label>
        <label>{t('brillianceRating')}<select value={settings.rating} disabled={busy}
          onChange={(event) => setSettings({ ...settings, rating: Number(event.target.value) })}>
          {Array.from({ length: 10 }, (_, index) => 800 + index * 200).map((value) => <option value={value} key={value}>{formatNumber.format(value)}</option>)}
        </select></label>
        <label>{t('experience')}<select value={settings.experience} disabled={busy}
          onChange={(event) => setSettings({ ...settings, experience: Number(event.target.value) })}>
          {(['openingLearning', 'openingClub', 'openingAdvanced'] as const).map((key, index) => <option value={index} key={key}>{t(key)}</option>)}
        </select></label>
      </div>
      <fieldset className="engine-fields">
        <legend>Grade loss thresholds ({settings.gradingModel === 'stockfish-wdl' ? 'expected points' : 'percentage points'})</legend>
        {(['Excellent', 'Good', 'Inaccuracy', 'Mistake'] as const).map((grade) =>
          <label key={grade}>{grade} · upper limit <input type="number"
            step={settings.gradingModel === 'stockfish-wdl' ? '.001' : '.1'} min={settings.gradingModel === 'stockfish-wdl' ? '.001' : '.1'}
            max={settings.gradingModel === 'stockfish-wdl' ? 1 : 100} required
            value={settings.expectedPoints[grade] * (settings.gradingModel === 'stockfish-wdl' ? 1 : 100)} disabled={busy} onChange={(event) => setSettings({
              ...settings, expectedPoints: { ...settings.expectedPoints, [grade]: Number(event.target.value) / (settings.gradingModel === 'stockfish-wdl' ? 1 : 100) },
            })} /></label>)}
      </fieldset>
      <div className="engine-actions">
        <button className="chess-button primary" disabled={busy}>{t('savePreferences')}</button>
        <button type="button" className="chess-button" disabled={busy} onClick={() => void save(brillianceDefaults)}>{t('restoreDefaults')}</button>
      </div>
      {saved && <p role="status">{t('savedForNewAnalyses')}</p>}
      {error && <p className="chess-message error" role="alert">{error}</p>}
    </form>
  </section>
}
