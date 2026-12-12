import { useEffect, useRef, useState } from 'react'
import { ChevronRight, Monitor, ShieldCheck } from 'lucide-react'
import { ActivateAnalysisEngine, Lc0Status, MaiaStatus, PatriciaStatus } from '../wailsjs/go/main/App'
import { currentRoute, navigation, settingsSections } from './navigation'
import { Overview, PlannedSection, StoragePanel } from './views'
import { useStorageStatus } from './storage'
import { AnalysisLab } from './chess/AnalysisLab'
import { BoardAwarenessCoach, type AwarenessPosition } from './chess/BoardAwarenessCoach'
import { useChessComSync } from './chess/ChessComImport'
import { GameSyncPanel, useLinkedGameSync } from './chess/GameSync'
import { MyGames } from './chess/MyGames'
import { EngineSettings } from './chess/EngineSettings'
import { type AnalysisEngine, useEngineStatus } from './chess/useEngine'
import { readPlayingStyle, savePlayingStyle, type PlayingStyle } from './chess/playingStyle'
import { PlayingStyleSelect } from './chess/PlayingStyleSelect'
import { Training } from './chess/Training'
import { LessonsChapter } from './chess/LessonsChapter'
import { PlayerProfileView } from './chess/PlayerProfile'
import { CoachSettings } from './CoachSettings'
import { CoachWorkspace, type CoachPosition } from './CoachWorkspace'
import { PlayOffline } from './chess/PlayOffline'
import { OpeningTrainer } from './chess/OpeningTrainer'
import { StatisticsView } from './chess/StatisticsView'
import { AlgorithmSettings, AppearanceSettings, OfflineSettings } from './WorkspaceSettings'
import { parsePreferences, preferencesKey, type Preferences } from './preferences'
import { PreferencesContext } from './preferencesContext'
import { message, type Message } from './localization'
import { Onboarding } from './Onboarding'
import { onboardingKey, readOnboarding, type OnboardingState } from './onboardingState'

type EngineChoice = 'Automatic' | AnalysisEngine
const engineChoices: EngineChoice[] = ['Automatic', 'Stockfish', 'Patricia', 'Lc0', 'Maia']
const engineChoiceKey = 'chess-nexus.analysis-engine'

export function App() {
  const [{ section, gameId, gamePly, settingsSection, lesson }, setRoute] = useState(currentRoute)
  const storage = useStorageStatus()
  const linkedSync = useLinkedGameSync(section.id === 'overview' || section.id === 'games' ? section.id : undefined)
  const linkedChessCom = linkedSync.accounts.find(account => account.platform === 'chesscom')?.username
  const chessCom = useChessComSync(!linkedChessCom)
  const chessComPlayer = linkedChessCom ?? chessCom.settings.username
  const libraryRevision = chessCom.revision + linkedSync.revision
  const [playingStyle, setPlayingStyle] = useState(readPlayingStyle)
  const [coachPosition, setCoachPosition] = useState<CoachPosition>()
  const [awarenessPosition, setAwarenessPosition] = useState<AwarenessPosition>()
  const [preferences, setPreferences] = useState(() => parsePreferences(localStorage.getItem(preferencesKey)))
  const [onboarding, setOnboarding] = useState(() =>
    readOnboarding(localStorage.getItem(onboardingKey), localStorage.getItem(preferencesKey) !== null))
  function updateOnboarding(change: Partial<OnboardingState>) {
    setOnboarding((current) => ({ ...current, ...change }))
  }
  useEffect(() => { localStorage.setItem(onboardingKey, JSON.stringify(onboarding)) }, [onboarding])
  function updatePreferences(change: Partial<Preferences>) {
    setPreferences((current) => ({ ...current, ...change }))
  }
  useEffect(() => { localStorage.setItem(preferencesKey, JSON.stringify(preferences)) }, [preferences])
  useEffect(() => { document.documentElement.lang = preferences.language }, [preferences.language])
  const t = (key: Message) => message(preferences.language, key)
  function changePlayingStyle(style: PlayingStyle) {
    setPlayingStyle(style)
    savePlayingStyle(style)
  }
  const engine = useEngineStatus(['analysis', 'settings', 'profile', 'play', 'openings', 'welcome'].includes(section.id))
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
    if (!window.location.hash && !onboarding.complete) window.location.hash = 'welcome'
    return () => window.removeEventListener('hashchange', handleNavigation)
  }, [])

  useEffect(() => {
    main.current?.scrollTo(0, 0)
  }, [section, gameId, settingsSection, lesson])

  return (
    <PreferencesContext value={{ preferences, update: updatePreferences }}>
    <div className="shell grid" data-workspace={preferences.workspace} data-board={preferences.board} data-motion={preferences.animations}>
      <button className="skip-content" type="button" onClick={() => main.current?.focus()}>{t('skipContent')}</button>
      <aside className="sidebar flex flex-col" aria-label="Sidebar">
        <a className="brand flex items-center" href="#overview" aria-label="Pawnix overview">
          <span className="brand-mark" aria-hidden="true">♞</span>
          <span className="brand-name">Pawn<span>ix</span></span>
        </a>
        <nav className="navigation" aria-label={t('mainNavigation')}>
          {navigation.map((group) => (
            <div className="nav-group" key={group.label} role="group" aria-label={t(group.label)}>
              <p className="nav-caption" aria-hidden="true">{t(group.label)}</p>
              {group.sections.map(({ id, icon: Icon }) => (
                <a
                  className="nav-link flex items-center"
                  key={id}
                  href={`#${id}`}
                  title={t(id)}
                  aria-label={t(id)}
                  aria-current={section.id === id ? 'page' : undefined}
                >
                  <Icon size={17} aria-hidden="true" />
                  <span className="nav-label">{t(id)}</span>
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
          <select className="compact-navigation" aria-label={t('mainNavigation')} value={section.id}
            onChange={event => { window.location.hash = event.target.value }}>
            {section.id === 'welcome' && <option value="welcome">{t('welcome')}</option>}
            {navigation.map(group => <optgroup key={group.label} label={t(group.label)}>
              {group.sections.map(item => <option key={item.id} value={item.id}>{t(item.id)}</option>)}
            </optgroup>)}
          </select>
          <div className="breadcrumbs flex items-center">
            <span>{t('workspace')}</span><ChevronRight size={13} aria-hidden="true" />
            <span className="current-crumb">{t(section.id)}</span>
          </div>
          <div className="workspace-tools flex items-center">
            <PlayingStyleSelect value={playingStyle} onChange={changePlayingStyle} />
            <span className="offline-label flex items-center" title={t('offlineWorkspace')}><ShieldCheck size={15} aria-hidden="true" /><span>{t('offlineWorkspace')}</span></span>
          </div>
        </header>
        <main className="main-view" ref={main} tabIndex={-1}>
          <div className={'content section-' + section.id}>
            {section.id !== 'overview' && <div className="page-heading">
              <h1>{t(section.id)}</h1>
              {section.id !== 'welcome' && <p>{t(section.summary ?? 'settingsSummary')}</p>}
            </div>}
            {section.id === 'welcome' && <Onboarding state={onboarding} change={updateOnboarding} engineStatus={engine.status}
              engineError={engine.error} acceptEngine={engine.accept} chessCom={chessCom}
              finish={() => { updateOnboarding({ complete: true }); window.location.hash = 'overview' }} />}
            {section.id === 'overview' && <Overview storage={storage} revision={libraryRevision} />}
            {section.id === 'statistics' && <StatisticsView username={chessComPlayer}
              contact={chessCom.settings.contact} importRevision={libraryRevision} />}
            {section.id === 'settings' && <div className="settings-stack">
              <nav className="settings-sections" aria-label={t('settingsCategories')}>
                {settingsSections.map((name) =>
                  <a key={name} href={'#settings/' + name} className="chess-button" aria-current={settingsSection === name ? 'location' : undefined}>
                    {t(name === 'analysis' ? 'analysisSettings' : name)}
                  </a>)}
              </nav>
              {settingsSection === 'general' && <div className="settings-stack settings-grid">
                <AppearanceSettings /><OfflineSettings />
                <GameSyncPanel state={linkedSync} settings />
                <section className="panel engine-panel"><h2>{t('setup')}</h2>
                  <div className="engine-actions">
                    {!onboarding.complete && <a className="chess-button" href="#welcome">{t('resumeSetup')}</a>}
                    <a className="chess-button" href="#welcome" onClick={() => updateOnboarding({ step: 0, complete: false })}>{t('restartSetup')}</a>
                  </div>
                </section>
              </div>}
              {settingsSection === 'analysis' && <AlgorithmSettings />}
              {settingsSection === 'engines' && <div className="settings-stack settings-grid">
                <EngineSettings status={engine.status} error={engine.error} onSave={engine.accept} />
                <EngineSettings name="Patricia" status={patricia.status} error={patricia.error} onSave={patricia.accept} />
                <EngineSettings name="Lc0" status={lc0.status} error={lc0.error} onSave={lc0.accept} />
                <EngineSettings name="Maia" status={maia.status} error={maia.error} onSave={maia.accept} />
              </div>}
              {settingsSection === 'storage' && <StoragePanel storage={storage} details />}
              {settingsSection === 'coach' && <CoachSettings />}
            </div>}
            {section.id === 'games' && <MyGames chessCom={chessCom} linkedSync={linkedSync} />}
            {section.id === 'profile' && <PlayerProfileView defaultPlayer={chessComPlayer}
              stockfishReady={engine.status?.kind === 'ready'} />}
            {section.id === 'coach' && <CoachWorkspace position={coachPosition} />}
            {section.id === 'awareness' && <BoardAwarenessCoach source={awarenessPosition} />}
            <div hidden={section.id !== 'play'}>
              <PlayOffline active={section.id === 'play'} ready={engine.status?.kind === 'ready'} player={chessComPlayer} />
            </div>
            {section.id === 'openings' && <OpeningTrainer defaultPlayer={chessComPlayer} ready={engine.status?.kind === 'ready'} />}
            {section.id === 'lessons' && <LessonsChapter lesson={lesson} />}
            {(section.id === 'training' || section.id === 'replay') && <Training key={section.id} chessComPlayer={chessComPlayer} daily={section.id === 'training'}
              defaultStyle={section.id === 'replay' ? 'Best' : 'Tactical'} />}
            <div hidden={section.id !== 'analysis'}>
              <AnalysisLab active={section.id === 'analysis'} gameId={gameId} gamePly={gamePly} engineStatus={selectedEngine.status} stockfishRevision={engine.status?.revision}
                stockfishReady={engine.status?.kind === 'ready'} engineError={selectedEngine.error} playingStyle={playingStyle} onPlayingStyleChange={changePlayingStyle}
                engineName={activeEngine} engineChoice={engineChoice} engineChoices={engineChoices} onEngineChoice={chooseEngine}
                onAwareness={(position) => { setAwarenessPosition(position); window.location.hash = 'awareness' }}
                onCoach={(position) => { setCoachPosition(position); window.location.hash = 'coach' }} />
            </div>
            {section.planned && <PlannedSection section={section} />}
          </div>
        </main>
      </div>
    </div>
    </PreferencesContext>
  )
}
