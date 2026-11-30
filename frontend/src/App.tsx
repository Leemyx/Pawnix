import { useEffect, useRef, useState } from 'react'
import { ChevronRight, Monitor, ShieldCheck } from 'lucide-react'
import { Lc0Status, PatriciaStatus } from '../wailsjs/go/main/App'
import { currentRoute, navigation } from './navigation'
import { Overview, PlannedSection, StoragePanel } from './views'
import { useStorageStatus } from './storage'
import { AnalysisLab } from './chess/AnalysisLab'
import { MyGames } from './chess/MyGames'
import { EngineSettings } from './chess/EngineSettings'
import { useEngineStatus } from './chess/useEngine'
import { playingStyles, readPlayingStyle, savePlayingStyle } from './chess/playingStyle'

export function App() {
  const [{ section, gameId }, setRoute] = useState(currentRoute)
  const storage = useStorageStatus()
  const [playingStyle, setPlayingStyle] = useState(readPlayingStyle)
  const engine = useEngineStatus(section.id === 'analysis' || section.id === 'settings')
  const patricia = useEngineStatus(section.id === 'settings', PatriciaStatus)
  const lc0 = useEngineStatus(section.id === 'settings', Lc0Status)
  const main = useRef<HTMLElement>(null)

  useEffect(() => {
    const handleNavigation = () => setRoute(currentRoute())
    window.addEventListener('hashchange', handleNavigation)
    return () => window.removeEventListener('hashchange', handleNavigation)
  }, [])

  useEffect(() => {
    main.current?.scrollTo(0, 0)
  }, [section, gameId])

  return (
    <div className="shell grid">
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
          <div className="flex items-center gap-3">
            <select className="chess-button" aria-label="Playing style" value={playingStyle} onChange={(event) => {
              const style = playingStyles.find((item) => item === event.target.value)
              if (style) {
                setPlayingStyle(style)
                savePlayingStyle(style)
              }
            }}>
              {playingStyles.map((style) => <option key={style}>{style}</option>)}
            </select>
            <span className="offline-label flex items-center"><ShieldCheck size={15} aria-hidden="true" /> Offline workspace</span>
          </div>
        </header>
        <main className="main-view" ref={main}>
          <div className="content">
            <div className="page-heading" key={section.id}>
              <h1>{section.label}</h1>
              <p>{section.id === 'overview' ? 'Your home for games, analysis, and training.' : section.summary ?? 'View your desktop workspace and local storage details.'}</p>
            </div>
            {section.id === 'overview' && <Overview storage={storage} />}
            {section.id === 'settings' && <div className="settings-stack">
              <EngineSettings status={engine.status} error={engine.error} onSave={engine.accept} />
              <StoragePanel storage={storage} details />
              <EngineSettings name="Patricia" status={patricia.status} error={patricia.error} onSave={patricia.accept} />
              <EngineSettings name="Lc0" status={lc0.status} error={lc0.error} onSave={lc0.accept} />
            </div>}
            {section.id === 'games' && <MyGames />}
            <div hidden={section.id !== 'analysis'}>
              <AnalysisLab active={section.id === 'analysis'} gameId={gameId} engineStatus={engine.status} engineError={engine.error} playingStyle={playingStyle} />
            </div>
            {section.planned && <PlannedSection section={section} />}
          </div>
        </main>
      </div>
    </div>
  )
}
