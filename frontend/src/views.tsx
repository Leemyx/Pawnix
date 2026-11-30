import { ArrowRight, ArrowUpRight, Database, LibraryBig } from 'lucide-react'
import knight from './assets/knight.webp'
import type { Section } from './navigation'
import type { StorageState } from './storage'
import pieceCopyright from './assets/pieces/COPYRIGHT.txt?raw'
import pieceLicense from './assets/pieces/LICENSE.txt?raw'
import chessLicense from '../node_modules/chess.js/LICENSE?raw'
import chessGoLicense from './assets/licenses/chess-go.txt?raw'

export function Overview({ storage }: { storage: StorageState }) {
  return (
    <>
      <section className="hero relative overflow-hidden" aria-labelledby="hero-heading">
        <img className="hero-art" src={knight} alt="" />
        <div className="hero-copy relative">
          <h2 id="hero-heading">Your local chess<br />workspace.</h2>
          <p>Keep your chess study and training in one place on your computer.</p>
          <a className="primary-link inline-flex items-center" href="#games">
            Open My Games <ArrowRight size={17} aria-hidden="true" />
          </a>
        </div>
      </section>

      <div className="overview-grid grid">
        <section className="panel" aria-labelledby="games-heading">
          <header className="panel-header flex items-center">
            <span className="tile-icon"><LibraryBig size={18} aria-hidden="true" /></span>
            <div><h2 id="games-heading">Game library</h2><p>Your games on this device</p></div>
          </header>
          <div className="empty-state">
            <h3>Review your saved games</h3>
            <p>Import PGN files and reopen games from My Games.</p>
          </div>
        </section>
        <StoragePanel storage={storage} />
      </div>
    </>
  )
}

export function StoragePanel({ storage, details = false }: { storage: StorageState; details?: boolean }) {
  const label = { loading: 'Checking database', ready: 'Database ready', error: 'Database unavailable' }[storage.kind]

  return (
    <section className="panel storage-panel" aria-labelledby="storage-heading">
      <header className="panel-header flex items-center">
        <span className="tile-icon"><Database size={18} aria-hidden="true" /></span>
        <div><h2 id="storage-heading">Local storage</h2><p>SQLite database</p></div>
      </header>
      <div className="storage-body" role="status" aria-atomic="true">
        <div className="storage-status flex items-center justify-between">
          <span className={`status-label flex items-center ${storage.kind}`}><span aria-hidden="true" />{label}</span>
          {storage.kind === 'ready' && <span className="schema-version">Schema v{storage.status.schemaVersion}</span>}
        </div>
        {storage.kind === 'error' && <p className="storage-error">{storage.message}</p>}
        {details && storage.kind === 'ready' && (
          <dl className="database-location">
            <dt>Database file</dt>
            <dd>{storage.status.path}</dd>
          </dl>
        )}
      </div>
      {details && <details className="third-party-notices">
        <summary>Third-party notices</summary>
        <h3>Chessnut pieces</h3>
        <pre>{pieceCopyright + '\n' + pieceLicense}</pre>
        <h3>chess.js</h3>
        <pre>{chessLicense}</pre>
        <h3>Go chess library</h3>
        <pre>{chessGoLicense}</pre>
      </details>}
      {!details && <a className="text-link inline-flex items-center" href="#settings">Storage settings <ArrowUpRight size={15} aria-hidden="true" /></a>}
    </section>
  )
}

export function PlannedSection({ section }: { section: Section }) {
  const Icon = section.icon
  return (
    <section className="panel planned-panel flex items-center gap-4" aria-label="Availability">
      <span className="tile-icon"><Icon size={22} aria-hidden="true" /></span>
      <p>{section.planned}</p>
    </section>
  )
}
