import { lazy, memo, Suspense, useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { ChevronRight, Monitor, PanelLeft, ShieldCheck } from 'lucide-react'
import { ActivateAnalysisEngine, Lc0Status, MaiaStatus, PatriciaStatus } from '../wailsjs/go/main/App'
import { currentRoute, navigation, settingsSections } from './navigation'
import { Overview, PlannedSection, StoragePanel } from './views'
import { useStorageStatus } from './storage'
import { useChessComSync } from './chess/ChessComImport'
import { GameSyncPanel, useLinkedGameSync } from './chess/GameSync'
import { type AnalysisEngine, useEngineStatus } from './chess/useEngine'
import { readPlayingStyle, savePlayingStyle, type PlayingStyle } from './chess/playingStyle'
import { PlayingStyleSelect } from './chess/PlayingStyleSelect'
import type { CoachPosition } from './CoachWorkspace'
import { parsePreferences, preferencesKey, type Preferences } from './preferences'
import { PreferencesContext } from './preferencesContext'
import { message, type Message } from './localization'
import { onboardingKey, readOnboarding, type OnboardingState } from './onboardingState'

const Onboarding = lazy(() => import('./Onboarding').then(module => ({ default: module.Onboarding })))
const CoachSettings = lazy(() => import('./CoachSettings').then(module => ({ default: module.CoachSettings })))
const CoachWorkspace = lazy(() => import('./CoachWorkspace').then(module => ({ default: module.CoachWorkspace })))
const AppearanceSettings = lazy(() => import('./WorkspaceSettings').then(module => ({ default: module.AppearanceSettings })))
const OfflineSettings = lazy(() => import('./WorkspaceSettings').then(module => ({ default: module.OfflineSettings })))
const AlgorithmSettings = lazy(() => import('./WorkspaceSettings').then(module => ({ default: module.AlgorithmSettings })))
const EngineSettings = lazy(() => import('./chess/EngineSettings').then(module => ({ default: module.EngineSettings })))
const AnalysisLab = lazy(() => import('./chess/AnalysisLab').then(module => ({ default: module.AnalysisLab })))
const PlayOffline = lazy(() => import('./chess/PlayOffline').then(module => ({ default: module.PlayOffline })))
const OpeningTrainer = lazy(() => import('./chess/OpeningTrainer').then(module => ({ default: module.OpeningTrainer })))
const StatisticsView = lazy(() => import('./chess/StatisticsView').then(module => ({ default: module.StatisticsView })))
const LessonsChapter = lazy(() => import('./chess/LessonsChapter').then(module => ({ default: module.LessonsChapter })))
const MyGames = lazy(() => import('./chess/MyGames').then(module => ({ default: module.MyGames })))
const PlayerProfileView = lazy(() => import('./chess/PlayerProfile').then(module => ({ default: module.PlayerProfileView })))
const Training = lazy(() => import('./chess/Training').then(module => ({ default: module.Training })))
const SavedExercise = lazy(() => import('./chess/Training').then(module => ({ default: module.SavedExercise })))

// Delay heavy boards until first use, then preserve the study and match across navigation.
const BoardPage = memo(function BoardPage({ active, children }: { active: boolean; children: ReactNode }) {
  const [visited, setVisited] = useState(active)
  useEffect(() => { if (active) setVisited(true) }, [active])
  if (!visited && !active) return null
  return <div hidden={!active}>{children}</div>
}, (previous, next) => !previous.active && !next.active)

type EngineChoice = 'Automatic' | AnalysisEngine
const engineChoices: EngineChoice[] = ['Automatic', 'Stockfish', 'Patricia', 'Lc0', 'Maia']
const engineChoiceKey = 'chess-nexus.analysis-engine'

export function App() {
  const [compact, setCompact] = useState(() => {
    try { return localStorage.getItem('pawnix.compactNav') === 'true' } catch { return false }
  })
  const [{ section, gameId, gamePly, exerciseId, settingsSection, lesson }, setRoute] = useState(currentRoute)
  const storage = useStorageStatus()
  const linkedSync = useLinkedGameSync(section.id === 'overview' || section.id === 'games' ? section.id : undefined)
  const linkedChessCom = linkedSync.accounts.find(account => account.platform === 'chesscom')?.username
  const chessCom = useChessComSync(!linkedChessCom)
  const chessComPlayer = linkedChessCom ?? chessCom.settings.username
  const libraryRevision = chessCom.revision + linkedSync.revision
  const [playingStyle, setPlayingStyle] = useState(readPlayingStyle)
  const [coachPosition, setCoachPosition] = useState<CoachPosition>()
  const [preferences, setPreferences] = useState(() => parsePreferences(localStorage.getItem(preferencesKey)))
  const [onboarding, setOnboarding] = useState(() =>
    readOnboarding(localStorage.getItem(onboardingKey), localStorage.getItem(preferencesKey) !== null))
  function updateOnboarding(change: Partial<OnboardingState>) {
    setOnboarding((current) => ({ ...current, ...change }))
  }
  useEffect(() => { localStorage.setItem(onboardingKey, JSON.stringify(onboarding)) }, [onboarding])
  const updatePreferences = useCallback((change: Partial<Preferences>) => {
    setPreferences((current) => ({ ...current, ...change }))
  }, [])
  const preferenceValue = useMemo(() => ({ preferences, update: updatePreferences }), [preferences, updatePreferences])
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
    const content = main.current?.firstElementChild
    if (!content || !content.closest('[data-motion=true]') || matchMedia('(prefers-reduced-motion: reduce)').matches) return
    const entrance = content.animate([{ opacity: .5, transform: 'translateY(5px)' }, { opacity: 1, transform: 'none' }],
      { duration: 190, easing: 'ease-out' })
    return () => entrance.cancel()
  }, [section, gameId, exerciseId, settingsSection, lesson])

  return (
    <PreferencesContext value={preferenceValue}>
    <div className="shell grid" data-compact={compact} data-workspace={preferences.workspace} data-board={preferences.board} data-motion={preferences.animations}>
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
            <button type="button" className="rail-toggle" title={t('railToggle')} aria-label={t('railToggle')}
              aria-expanded={!compact} onClick={() => {
                setCompact(!compact)
                try { localStorage.setItem('pawnix.compactNav', String(!compact)) } catch { /* Session only. */ }
              }}><PanelLeft size={17} /></button>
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
              {section.id !== 'welcome' && section.id !== 'profile' && <p>{t(section.summary ?? 'settingsSummary')}</p>}
            </div>}
            <Suspense fallback={<div role="status" className="panel notation-panel">…</div>}>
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
              {section.id === 'openings' && <OpeningTrainer defaultPlayer={chessComPlayer} ready={engine.status?.kind === 'ready'} />}
              {section.id === 'lessons' && <LessonsChapter lesson={lesson} />}
              {section.id === 'training' && (exerciseId
                ? <SavedExercise key={exerciseId} id={exerciseId} />
                : <Training chessComPlayer={chessComPlayer} />)}
              <BoardPage active={section.id === 'play'}>
                <PlayOffline active={section.id === 'play'} ready={engine.status?.kind === 'ready'} player={chessComPlayer} />
              </BoardPage>
              <BoardPage active={section.id === 'analysis'}>
                <AnalysisLab active={section.id === 'analysis'} gameId={gameId} gamePly={gamePly} engineStatus={selectedEngine.status} stockfishRevision={engine.status?.revision}
                  stockfishReady={engine.status?.kind === 'ready'} engineError={selectedEngine.error} playingStyle={playingStyle} onPlayingStyleChange={changePlayingStyle}
                  engineName={activeEngine} engineChoice={engineChoice} engineChoices={engineChoices} onEngineChoice={chooseEngine}
                  onCoach={(position) => { setCoachPosition(position); window.location.hash = 'coach' }} />
              </BoardPage>
            </Suspense>
            {section.planned && <PlannedSection section={section} />}
          </div>
        </main>
      </div>
    </div>
    </PreferencesContext>
  )
}
