import { useEffect, useState } from 'react'
import { ArrowRight, ArrowUpRight, CalendarCheck, Database, FlaskConical, LibraryBig } from 'lucide-react'
import { ExportDatabaseBackup, LibraryCounts, ListGames, PlayerProfile, PreviewDatabaseBackup, RecoverBackupGames, RecoverBackupReviews, StageDatabaseRestore, TrainingPlan } from '../wailsjs/go/main/App'
import type { intelligence, storage as records } from '../wailsjs/go/models'
import knight from './assets/knight.webp'
import type { Section } from './navigation'
import type { StorageState } from './storage'
import { errorMessage } from './chess/study'
import { Dialog } from './chess/NotationDialog'
import { message } from './localization'
import { usePreferences } from './preferencesContext'
import pieceCopyright from './assets/pieces/COPYRIGHT.txt?raw'
import pieceLicense from './assets/pieces/LICENSE.txt?raw'
import kaneoLicense from './assets/licenses/kaneo-cc-by-4.0.txt?raw'
import kaneoAttribution from './assets/pieces/kaneo/ATTRIBUTION.txt?raw'
import chessLicense from '../node_modules/chess.js/LICENSE?raw'
import chessGoLicense from './assets/licenses/chess-go.txt?raw'

export function Overview({ storage, revision }: { storage: StorageState; revision: number }) {
  const [counts, setCounts] = useState<records.LibraryCounts>()
  const [recent, setRecent] = useState<records.GameSummary[]>()
  const [plan, setPlan] = useState<records.TrainingPlan>()
  const [priority, setPriority] = useState<intelligence.Weakness>()
  const [unavailable, setUnavailable] = useState(false)
  useEffect(() => {
    if (storage.kind !== 'ready') return
    let active = true
    const failed = () => { if (active) setUnavailable(true) }
    setUnavailable(false)
    void LibraryCounts().then((value) => { if (active) setCounts(value) }).catch(failed)
    void ListGames('', 'completed', 0).then((page) => { if (active) setRecent(page.games.slice(0, 4)) }).catch(failed)
    void TrainingPlan().then((value) => { if (active) setPlan(value) }).catch(failed)
    void PlayerProfile().then((value) => { if (active) setPriority(value?.weaknesses.find((item) => item.priority === 1)) }).catch(failed)
    return () => { active = false }
  }, [storage.kind, revision])
  const focus = plan?.skills.find((skill) => skill.due > 0)
  return (
    <div className="dashboard-stack">
      <section className="hero relative overflow-hidden" aria-labelledby="hero-heading">
        <img className="hero-art" src={knight} alt="" />
        <div className="hero-copy relative">
          <h1 id="hero-heading">Your chess workspace</h1>
          <p>Analyze positions, revisit your games, and practice with local engines.</p>
          <div className="hero-actions">
            <a className="primary-link inline-flex items-center" href={recent?.[0] ? '#analysis/' + recent[0].id : '#analysis'}>
              {recent?.[0] ? 'Open latest game' : 'Open Analysis Lab'} <ArrowRight size={17} aria-hidden="true" />
            </a>
            <a className="chess-button" href="#games">My Games</a>
          </div>
        </div>
      </section>
      <dl className="metric-grid">
        <div className="panel metric"><dt><LibraryBig size={16} aria-hidden="true" /> Completed games</dt><dd>{counts?.completed ?? '—'}</dd></div>
        <div className="panel metric"><dt><FlaskConical size={16} aria-hidden="true" /> Fully analyzed</dt><dd>{counts?.reviewed ?? '—'}</dd><a className="text-link" href="#statistics">View statistics <ArrowUpRight size={14} aria-hidden="true" /></a></div>
        <div className="panel metric"><dt><CalendarCheck size={16} aria-hidden="true" /> Reviews today</dt><dd>{plan ? <>{plan.today}<small> / 3</small></> : '—'}</dd></div>
      </dl>
      {unavailable && <p className="chess-message error" role="status">Some local data could not be loaded.</p>}
      <div className="dashboard-columns overview-columns">
        <section className="panel insight-card" aria-labelledby="games-heading">
          <div className="card-line"><h2 id="games-heading">Recent games</h2><a className="text-link" href="#games">Open library <ArrowUpRight size={14} aria-hidden="true" /></a></div>
          {recent?.length ? <ul className="recent-games">
            {recent.map((game) => <li key={game.id}>
              <a href={'#analysis/' + game.id}>
                <span><strong>{game.white === '?' ? 'White' : game.white} vs {game.black === '?' ? 'Black' : game.black}</strong>
                  <small>{game.playedOn.includes('?') ? 'Date unavailable' : game.playedOn.replaceAll('.', '-')}</small></span>
                <span className="recent-result">{game.result}<ArrowUpRight size={15} aria-hidden="true" /></span>
              </a>
            </li>)}
          </ul> : <p className="empty-inline">{recent ? 'Import a PGN or finish an offline match to add your first game.' : 'No recent games to show.'}</p>}
        </section>
        <div className="dashboard-stack">
          <section className="panel insight-card next-practice">
            <h2>Today’s practice</h2>
            {focus ? <p>{focus.due} {focus.style.toLowerCase()} {focus.due === 1 ? 'exercise is ready' : 'exercises are ready'} for review.</p>
              : priority ? <p>{priority.label}. {priority.practice}</p>
                : <p>Build practice positions from your completed games.</p>}
            <a className="text-link" href={focus || !priority ? '#training' : '#profile'}>
              {focus ? 'Review exercises' : priority ? 'See your profile' : 'Open Daily Training'} <ArrowRight size={14} aria-hidden="true" />
            </a>
          </section>
          <StoragePanel storage={storage} />
        </div>
      </div>
    </div>
  )
}

export function StoragePanel({ storage, details = false }: { storage: StorageState; details?: boolean }) {
  const { preferences: { language } } = usePreferences()
  const label = { loading: 'Checking database', ready: 'Database ready', error: 'Database unavailable' }[storage.kind]
  const [backupAction, setBackupAction] = useState<'export' | 'inspect' | 'recover' | 'reviews' | 'restore'>()
  const [backupPath, setBackupPath] = useState('')
  const [backupPreview, setBackupPreview] = useState<records.BackupPreview>()
  const [recoveredGames, setRecoveredGames] = useState<records.ImportResult>()
  const [recoveredReviews, setRecoveredReviews] = useState<records.RecoveredReviews>()
  const [backupError, setBackupError] = useState('')
  const [restoreConfirmation, setRestoreConfirmation] = useState(false)
  const [restoreQueued, setRestoreQueued] = useState(false)

  async function exportBackup() {
    setBackupAction('export')
    setBackupError('')
    setBackupPath('')
    try { setBackupPath(await ExportDatabaseBackup()) }
    catch (cause: unknown) { setBackupError(errorMessage(cause)) }
    finally { setBackupAction(undefined) }
  }

  async function inspectBackup() {
    setBackupAction('inspect')
    setBackupError('')
    setBackupPreview(undefined)
    setRecoveredGames(undefined)
    setRecoveredReviews(undefined)
    try { setBackupPreview(await PreviewDatabaseBackup() || undefined) }
    catch (cause: unknown) { setBackupError(errorMessage(cause)) }
    finally { setBackupAction(undefined) }
  }

  async function recoverGames(path: string) {
    setBackupAction('recover')
    setBackupError('')
    setRecoveredGames(undefined)
    try { setRecoveredGames(await RecoverBackupGames(path)) }
    catch (cause: unknown) { setBackupError(errorMessage(cause)) }
    finally { setBackupAction(undefined) }
  }

  async function recoverReviews(path: string) {
    setBackupAction('reviews')
    setBackupError('')
    setRecoveredReviews(undefined)
    try { setRecoveredReviews(await RecoverBackupReviews(path)) }
    catch (cause: unknown) { setBackupError(errorMessage(cause)) }
    finally { setBackupAction(undefined) }
  }

  async function stageRestore(path: string) {
    setBackupAction('restore')
    setBackupError('')
    try {
      await StageDatabaseRestore(path)
      setRestoreQueued(true)
      setRestoreConfirmation(false)
    } catch (cause: unknown) {
      setBackupError(errorMessage(cause))
    } finally {
      setBackupAction(undefined)
    }
  }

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
        {storage.kind === 'ready' && storage.status.restoreError &&
          <p className="chess-message error" role="alert">{message(language, 'backupRestoreFailed')} {storage.status.restoreError}</p>}
        {storage.kind === 'ready' && storage.status.restoreSafetyBackup && <>
          {!storage.status.restoreError && <p role="status">{message(language, 'backupRestoreComplete')}</p>}
          <dl className="database-location">
            <dt>{message(language, 'backupRestoreSafety')}</dt>
            <dd>{storage.status.restoreSafetyBackup}</dd>
          </dl>
        </>}
        {details && storage.kind === 'ready' && (
          <dl className="database-location">
            <dt>Database file</dt>
            <dd>{storage.status.path}</dd>
          </dl>
        )}
      </div>
      {details && <div className="storage-body">
        <div className="coordinate-actions">
          <button className="chess-button" type="button" disabled={Boolean(backupAction) || storage.kind !== 'ready'} onClick={() => void exportBackup()}>
            {backupAction === 'export' ? 'Saving backup…' : 'Export database backup'}
          </button>
          <button className="chess-button" type="button" disabled={Boolean(backupAction)} onClick={() => void inspectBackup()}>
            {backupAction === 'inspect' ? 'Checking backup…' : 'Inspect backup'}
          </button>
        </div>
        <p className="card-note">Copy saved games, analyses, and training history to a SQLite file.</p>
        {backupPath && <dl className="database-location" role="status"><dt>Backup saved</dt><dd>{backupPath}</dd></dl>}
        {restoreQueued && <p className="chess-message success" role="status">{message(language, 'backupRestoreQueued')}</p>}
        {backupPreview && <>
          <dl className="database-location" role="status">
            <dt>Backup passed SQLite integrity check</dt><dd>{backupPreview.path}</dd>
            <dt>Contents</dt><dd>{backupPreview.games} games · {backupPreview.reviews} saved reviews · {backupPreview.exercises} exercises · Schema v{backupPreview.schemaVersion}</dd>
          </dl>
          {backupPreview.games > 0 && storage.kind === 'ready' && <div className="storage-body">
            <div className="coordinate-actions">
              <button className="chess-button" type="button" disabled={Boolean(backupAction)} onClick={() => void recoverGames(backupPreview.path)}>
                {backupAction === 'recover' ? 'Recovering games…' : 'Recover games'}
              </button>
              {backupPreview.reviews > 0 && <button className="chess-button" type="button" disabled={Boolean(backupAction)}
                onClick={() => void recoverReviews(backupPreview.path)}>
                {backupAction === 'reviews' ? 'Recovering reviews…' : 'Recover reviews'}
              </button>}
            </div>
            <p className="card-note">Recover reviews for matching games in My Games. Existing analyses stay in your library.</p>
          </div>}
          {storage.kind === 'ready' && !restoreQueued &&
            <button className="chess-button" type="button" disabled={Boolean(backupAction)} onClick={() => {
              setBackupError('')
              setRestoreConfirmation(true)
            }}>{message(language, 'backupRestoreFull')}</button>}
        </>}
        {recoveredGames && <p role="status">{recoveredGames.added} games recovered · {recoveredGames.duplicates} duplicates skipped. <a href="#games">Open My Games</a></p>}
        {recoveredReviews && <p role="status">{recoveredReviews.added} reviews recovered · {recoveredReviews.kept} existing analyses kept · {recoveredReviews.missing} games missing.</p>}
        {backupError && !restoreConfirmation && <p className="chess-message error" role="alert">{backupError}</p>}
      </div>}
      {restoreConfirmation && backupPreview &&
        <Dialog title={message(language, 'backupRestoreFull')} onClose={() => { if (!backupAction) setRestoreConfirmation(false) }}>
          <p>{message(language, 'backupRestoreWarning')}</p>
          <p className="database-location">{backupPreview.path}</p>
          {backupError && <p className="chess-message error" role="alert">{backupError}</p>}
          <footer className="dialog-actions">
            <button className="chess-button" type="button" autoFocus disabled={Boolean(backupAction)}
              onClick={() => setRestoreConfirmation(false)}>{message(language, 'labCancel')}</button>
            <button className="chess-button" type="button" disabled={Boolean(backupAction)}
              onClick={() => void stageRestore(backupPreview.path)}>
              {message(language, backupAction === 'restore' ? 'backupRestorePreparing' : 'backupRestoreConfirm')}
            </button>
          </footer>
        </Dialog>}
      {details && <details className="third-party-notices">
        <summary>Third-party notices</summary>
        <h3>Kaneo pieces</h3>
        <pre>{kaneoAttribution + '\n' + kaneoLicense}</pre>
        <h3>Chessnut pieces</h3>
        <pre>{pieceCopyright + '\n' + pieceLicense}</pre>
        <h3>chess.js</h3>
        <pre>{chessLicense}</pre>
        <h3>Go chess library</h3>
        <pre>{chessGoLicense}</pre>
      </details>}
      {!details && <a className="text-link inline-flex items-center" href="#settings/storage">Storage settings <ArrowUpRight size={15} aria-hidden="true" /></a>}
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
