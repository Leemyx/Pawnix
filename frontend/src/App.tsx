import { useEffect, useRef, useState } from 'react'
import { ChevronRight, Monitor, ShieldCheck } from 'lucide-react'
import { currentSection, navigation } from './navigation'
import { Overview, PlannedSection, StoragePanel } from './views'
import { useStorageStatus } from './storage'

export function App() {
  const [section, setSection] = useState(currentSection)
  const storage = useStorageStatus()
  const main = useRef<HTMLElement>(null)

  useEffect(() => {
    const handleNavigation = () => setSection(currentSection())
    window.addEventListener('hashchange', handleNavigation)
    return () => window.removeEventListener('hashchange', handleNavigation)
  }, [])

  useEffect(() => {
    main.current?.scrollTo(0, 0)
  }, [section])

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
        <div className="sidebar-footer flex items-center" title="Desktop · v0.1.0">
          <Monitor size={15} aria-hidden="true" />
          <span>Desktop <span className="footer-divider">·</span> v0.1.0</span>
        </div>
      </aside>

      <div className="workspace flex min-w-0 flex-col">
        <header className="topbar flex items-center justify-between">
          <div className="breadcrumbs flex items-center">
            <span>Workspace</span><ChevronRight size={13} aria-hidden="true" />
            <span className="current-crumb">{section.label}</span>
          </div>
          <span className="offline-label flex items-center"><ShieldCheck size={15} aria-hidden="true" /> Offline workspace</span>
        </header>
        <main className="main-view" ref={main}>
          <div className="content" key={section.id}>
            <div className="page-heading">
              <h1>{section.label}</h1>
              <p>{section.id === 'overview' ? 'Your home for games, analysis, and training.' : section.summary ?? 'View your desktop workspace and local storage details.'}</p>
            </div>
            {section.id === 'overview' && <Overview storage={storage} />}
            {section.id === 'settings' && <StoragePanel storage={storage} details />}
            {section.planned && <PlannedSection section={section} />}
          </div>
        </main>
      </div>
    </div>
  )
}
