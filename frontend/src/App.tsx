import { useEffect, useRef, useState } from 'react'
import { ChevronRight, Monitor, ShieldCheck } from 'lucide-react'
import { ActivateAnalysisEngine, Lc0Status, MaiaStatus, PatriciaStatus } from '../wailsjs/go/main/App'
import { currentRoute, navigation, settingsSections } from './navigation'
import { Overview, PlannedSection, StoragePanel } from './views'
import { useStorageStatus } from './storage'
import { AnalysisLab } from './chess/AnalysisLab'
import { useChessComSync } from './chess/ChessComImport'
import { MyGames } from './chess/MyGames'
import { EngineSettings } from './chess/EngineSettings'
import { type AnalysisEngine, useEngineStatus } from './chess/useEngine'
import { readPlayingStyle, savePlayingStyle, type PlayingStyle } from './chess/playingStyle'
import { PlayingStyleSelect } from './chess/PlayingStyleSelect'
import { Training } from './chess/Training'
import { CoordinateTrainer } from './chess/CoordinateTrainer'
import { PieceLesson } from './chess/PieceLesson'
import { PieceLessons } from './chess/PieceLessons'
import { CheckLesson } from './chess/CheckLesson'
import { rookExercises } from './chess/rookExercises'
import { bishopExercises } from './chess/bishopExercises'
import { PlayerProfileView } from './chess/PlayerProfile'
import { CoachSettings } from './CoachSettings'
import { PlayOffline } from './chess/PlayOffline'
import { OpeningTrainer } from './chess/OpeningTrainer'
import { StatisticsView } from './chess/StatisticsView'
import { AlgorithmSettings, AppearanceSettings, OfflineSettings } from './WorkspaceSettings'
import { parsePreferences, preferencesKey, type Preferences } from './preferences'
import { PreferencesContext } from './preferencesContext'

type EngineChoice = 'Automatic' | AnalysisEngine
const engineChoices: EngineChoice[] = ['Automatic', 'Stockfish', 'Patricia', 'Lc0', 'Maia']
const engineChoiceKey = 'chess-nexus.analysis-engine'

export function App() {
  const [{ section, gameId, gamePly, settingsSection }, setRoute] = useState(currentRoute)
  const storage = useStorageStatus()
  const chessCom = useChessComSync()
  const [playingStyle, setPlayingStyle] = useState(readPlayingStyle)
  const [preferences, setPreferences] = useState(() => parsePreferences(localStorage.getItem(preferencesKey)))
  function updatePreferences(change: Partial<Preferences>) {
    setPreferences((current) => ({ ...current, ...change }))
  }
  useEffect(() => { localStorage.setItem(preferencesKey, JSON.stringify(preferences)) }, [preferences])
  function changePlayingStyle(style: PlayingStyle) {
    setPlayingStyle(style)
    savePlayingStyle(style)
  }
  const engine = useEngineStatus(['analysis', 'settings', 'profile', 'play', 'openings'].includes(section.id))
  const patricia = useEngineStatus(section.id === 'settings' || section.id === 'analysis', PatriciaStatus)
  const lc0 = useEngineStatus(section.id === 'settings' || section.id === 'analysis', Lc0Status)
  const maia = useEngineStatus(section.id === 'settings' || section.id === 'analysis', MaiaStatus)
  const [engineChoice, setEngineChoice] = useState<EngineChoice>(() =>
    engineChoices.find((choice) => choice === localStorage.getItem(engineChoiceKey)) ?? 'Automatic')
  function chooseEngine(value: string) {
    const choice = engineChoices.find((item) => item === value)
    if (!choice) return
    setEngineChoice(choice)
    localStorage.setItem(engineChoiceKey, choice)
  }

  useEffect(() => {
    if (section.id === 'analysis' && engineChoice !== 'Automatic' && engineChoice !== 'Stockfish') {
      void ActivateAnalysisEngine(engineChoice).catch(() => {})
    }
  }, [section.id, engineChoice])

  const attacking = playingStyle === 'Aggressive' || playingStyle === 'Hyper Aggressive'
  const activeEngine = engineChoice !== 'Automatic' ? engineChoice
    : engine.status?.config.profile === 'Battery Saver' ? 'Stockfish'
    : attacking && patricia.status?.kind === 'ready' ? 'Patricia'
    : playingStyle === 'Automatic' && lc0.status?.kind === 'ready' ? 'Lc0' : 'Stockfish'
  const selectedEngine = { Stockfish: engine, Patricia: patricia, Lc0: lc0, Maia: maia }[activeEngine]
  const main = useRef<HTMLElement>(null)

  useEffect(() => {
    const handleNavigation = () => setRoute(currentRoute())
    window.addEventListener('hashchange', handleNavigation)
    return () => window.removeEventListener('hashchange', handleNavigation)
  }, [])

  useEffect(() => {
    main.current?.scrollTo(0, 0)
  }, [section, gameId, settingsSection])

  return (
    <PreferencesContext value={{ preferences, update: updatePreferences }}>
    <div className="shell grid" data-workspace={preferences.workspace} data-board={preferences.board} data-motion={preferences.animations}>
      <button className="skip-content" type="button" onClick={() => main.current?.focus()}>Skip to content</button>
      <aside className="sidebar flex flex-col" aria-label="Sidebar">
        <a className="brand flex items-center" href="#overview" aria-label="Chess Nexus overview">
          <span className="brand-mark" aria-hidden="true">♞</span>
          <span className="brand-name">Chess<span> Nexus</span></span>
        </a>
        <nav className="navigation" aria-label="Main navigation">
          {navigation.map((group) => (
            <div className="nav-group" key={group.label} role="group" aria-label={group.label}>
              <p className="nav-caption" aria-hidden="true">{group.label}</p>
              {group.sections.map(({ id, label, icon: Icon }) => (
                <a
                  className="nav-link flex items-center"
                  key={id}
                  href={`#${id}`}
                  title={label}
                  aria-label={label}
                  aria-current={section.id === id ? 'page' : undefined}
                >
                  <Icon size={17} aria-hidden="true" />
                  <span className="nav-label">{label}</span>
                </a>
              ))}
            </div>
          ))}
        </nav>
        <div className="sidebar-footer flex items-center" title="Desktop · v0.2.0">
          <Monitor size={15} aria-hidden="true" />
          <span>Desktop <span className="footer-divider">·</span> v0.2.0</span>
        </div>
      </aside>

      <div className="workspace flex min-w-0 flex-col">
        <header className="topbar flex items-center justify-between">
          <div className="breadcrumbs flex items-center">
            <span>Workspace</span><ChevronRight size={13} aria-hidden="true" />
            <span className="current-crumb">{section.label}</span>
          </div>
          <div className="workspace-tools flex items-center">
            <PlayingStyleSelect value={playingStyle} onChange={changePlayingStyle} />
            <span className="offline-label flex items-center" title="Local workspace"><ShieldCheck size={15} aria-hidden="true" /><span>Offline workspace</span></span>
          </div>
        </header>
        <main className="main-view" ref={main} tabIndex={-1}>
          <div className={'content section-' + section.id}>
            {section.id !== 'overview' && <div className="page-heading">
              <h1>{section.label}</h1>
              <p>{section.summary ?? 'Configure local engines and storage.'}</p>
            </div>}
            {section.id === 'overview' && <Overview storage={storage} revision={chessCom.revision} />}
            {section.id === 'statistics' && <StatisticsView username={chessCom.settings.username}
              contact={chessCom.settings.contact} importRevision={chessCom.revision} />}
            {section.id === 'settings' && <div className="settings-stack">
              <nav className="settings-sections" aria-label="Settings categories">
                {settingsSections.map((name) =>
                  <a key={name} href={'#settings/' + name} className="chess-button" aria-current={settingsSection === name ? 'location' : undefined}>
                    {name[0].toUpperCase() + name.slice(1)}
                  </a>)}
              </nav>
              {settingsSection === 'general' && <div className="settings-stack settings-grid"><AppearanceSettings /><OfflineSettings /></div>}
              {settingsSection === 'analysis' && <AlgorithmSettings />}
              {settingsSection === 'engines' && <div className="settings-stack settings-grid">
                <EngineSettings status={engine.status} error={engine.error} onSave={engine.accept} />
                <EngineSettings name="Patricia" status={patricia.status} error={patricia.error} onSave={patricia.accept} />
                <EngineSettings name="Lc0" status={lc0.status} error={lc0.error} onSave={lc0.accept} />
                <EngineSettings name="Maia" status={maia.status} error={maia.error} onSave={maia.accept} />
              </div>}
              {settingsSection === 'storage' && <StoragePanel storage={storage} details />}
            </div>}
            {section.id === 'games' && <MyGames chessCom={chessCom} />}
            {section.id === 'profile' && <PlayerProfileView defaultPlayer={chessCom.settings.username}
              stockfishReady={engine.status?.kind === 'ready'} />}
            {section.id === 'coach' && <CoachSettings />}
            <div hidden={section.id !== 'play'}>
              <PlayOffline active={section.id === 'play'} ready={engine.status?.kind === 'ready'} player={chessCom.settings.username} />
            </div>
            {section.id === 'openings' && <OpeningTrainer defaultPlayer={chessCom.settings.username} ready={engine.status?.kind === 'ready'} />}
            {section.id === 'coordinates' && <CoordinateTrainer />}
            {section.id === 'rook' && <PieceLesson key="rook" piece="r" exercises={rookExercises}
              rule="A rook moves in a straight line along a row or column. Pieces in its path stop it." />}
            {section.id === 'bishop' && <PieceLesson key="bishop" piece="b" exercises={bishopExercises}
              rule="A bishop moves diagonally and stays on the same square color. Pieces in its path stop it." />}
            {section.id === 'pieces' && <PieceLessons />}
            {section.id === 'special-moves' && <PieceLessons group="special" />}
            {section.id === 'tactics-lessons' && <PieceLessons group="tactics" />}
            {section.id === 'rook-mate-lesson' && <PieceLessons group="endgames" />}
            {section.id === 'opening-principles' && <PieceLessons group="openings" />}
            {section.id === 'check-lesson' && <CheckLesson />}
            {(section.id === 'training' || section.id === 'replay') && <Training key={section.id} chessComPlayer={chessCom.settings.username} daily={section.id === 'training'}
              defaultStyle={section.id === 'replay' ? 'Best' : 'Tactical'} />}
            <div hidden={section.id !== 'analysis'}>
              <AnalysisLab active={section.id === 'analysis'} gameId={gameId} gamePly={gamePly} engineStatus={selectedEngine.status}
                stockfishReady={engine.status?.kind === 'ready'} engineError={selectedEngine.error} playingStyle={playingStyle} onPlayingStyleChange={changePlayingStyle}
                engineName={activeEngine} engineChoice={engineChoice} engineChoices={engineChoices} onEngineChoice={chooseEngine} />
            </div>
            {section.planned && <PlannedSection section={section} />}
          </div>
        </main>
      </div>
    </div>
    </PreferencesContext>
  )
}
