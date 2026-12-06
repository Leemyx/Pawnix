import { useEffect, useState } from 'react'
import { ArrowUpRight, ChevronLeft, ChevronRight, FilePlus, LibraryBig, Search } from 'lucide-react'
import { DeleteGames, FilterGames, LoadSavedGameReview } from '../../wailsjs/go/main/App'
import type { storage } from '../../wailsjs/go/models'
import { Dialog, NotationDialog } from './NotationDialog'
import { message } from '../localization'
import { usePreferences } from '../preferencesContext'
import { errorMessage } from './study'
import { importMessage, storePGN } from './library'
import { GameSyncPanel, type useLinkedGameSync } from './GameSync'
import { ChessComImport, type useChessComSync } from './ChessComImport'
import { reviewMoments } from './reviewMoments'
import { classificationName, MoveClassificationBadge } from './MoveClassification'

const pageSize = 40
const defaultFilters = { player: '', side: '', dateFrom: '', dateTo: '', minRating: 0, maxRating: 0, timeClass: '', analysisState: '' }
const resultNames = { '1-0': 'White won', '0-1': 'Black won', '1/2-1/2': 'Draw', '*': 'Unfinished' }
const analysisLabels: Record<string, string> = {
  saved: 'Review saved', started: 'Progress saved', metrics: 'Statistics saved', pending: 'Awaiting analysis',
}

function SavedGameMoments({ gameId }: { gameId: number }) {
  const { preferences: { language } } = usePreferences()
  const [open, setOpen] = useState(false)
  const [review, setReview] = useState<Awaited<ReturnType<typeof LoadSavedGameReview>> | null>()
  const [error, setError] = useState('')
  useEffect(() => {
    if (!open) return
    let current = true
    void LoadSavedGameReview(gameId).then((result) => {
      if (current) setReview(result ?? null)
    }).catch((cause: unknown) => {
      if (current) setError(errorMessage(cause))
    })
    return () => { current = false }
  }, [open, gameId])
  const moments = review ? reviewMoments(review.moves) : []
  return <details className="game-classification-preview" onToggle={(event) => setOpen(event.currentTarget.open)}>
    <summary>Classified moves</summary>
    {review === undefined && !error && <p role="status">Loading saved classifications…</p>}
    {review === null && <p>No saved classifications are available.</p>}
    {error && <p role="alert">{error}</p>}
    {review && (moments.length > 0
      ? <ul>{moments.map(({ ply, label, played }) => <li key={ply}>
          <a className="chess-button" href={'#analysis/' + gameId + '/' + ply}>
            {played} · {classificationName(label, language)}<MoveClassificationBadge name={label} />
          </a>
        </li>)}</ul>
      : <p>No standout moves in this review.</p>)}
  </details>
}

export function MyGames({ chessCom, linkedSync }: { chessCom: ReturnType<typeof useChessComSync>; linkedSync: ReturnType<typeof useLinkedGameSync> }) {
  const { preferences: { language, moveClassifications } } = usePreferences()
  const [search, setSearch] = useState('')
  const [result, setResult] = useState('')
  const [filters, setFilters] = useState(defaultFilters)
  const [offset, setOffset] = useState(0)
  const [page, setPage] = useState<storage.GamePage>()
  const [revision, setRevision] = useState(0)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [loading, setLoading] = useState(true)
  const [importing, setImporting] = useState(false)
  const [selectedGames, setSelectedGames] = useState<number[]>([])
  const [deleteSelection, setDeleteSelection] = useState<number[]>()
  const [deleting, setDeleting] = useState(false)
  const [deleteError, setDeleteError] = useState('')
  const [deletedCount, setDeletedCount] = useState(0)

  useEffect(() => {
    let active = true
    const timer = window.setTimeout(() => {
      FilterGames(search, result, offset, filters).then(
        (data) => {
          if (active) {
            setPage(data)
            setSelectedGames([])
          }
        },
        (cause: unknown) => { if (active) setError(errorMessage(cause)) },
      ).finally(() => { if (active) setLoading(false) })
    }, search ? 140 : 0)
    return () => { active = false; window.clearTimeout(timer) }
  }, [search, result, offset, revision, chessCom.revision, linkedSync.revision, filters])

  function refresh() {
    setLoading(true)
    setError('')
  }

  function filter<K extends keyof typeof defaultFilters>(key: K, value: typeof defaultFilters[K]) {
    setFilters({ ...filters, [key]: value, ...(key === 'player' && !String(value).trim() ? { side: '' } : {}) })
    setOffset(0)
    refresh()
  }

  async function removeSelected() {
    if (deleting || !deleteSelection?.length) return
    setDeleting(true)
    setDeleteError('')
    try {
      const count = await DeleteGames(deleteSelection)
      setDeletedCount(count)
      setNotice('')
      setSelectedGames([])
      setDeleteSelection(undefined)
      setOffset(0)
      refresh()
      setRevision((value) => value + 1)
    } catch (cause) {
      setDeleteError(errorMessage(cause))
    } finally {
      setDeleting(false)
    }
  }

  const filtered = search || result || Object.values(filters).some(Boolean)

  return (
    <>
      <GameSyncPanel state={linkedSync} />
      <section className="panel library-panel" aria-label="Saved games">
        <div className="library-tools">
          <div className="library-filters">
            <label className="search-field">
              <Search size={17} aria-hidden="true" />
              <input aria-label="Search games" placeholder="Search players, events, or dates" value={search} maxLength={200}
                onChange={(event) => { setSearch(event.target.value); setOffset(0); refresh() }} />
            </label>
            <select className="chess-field" aria-label="Filter by result" value={result}
              onChange={(event) => { setResult(event.target.value); setOffset(0); refresh() }}>
              <option value="">All results</option>
              {Object.entries(resultNames).map(([value, name]) => <option key={value} value={value}>{name}</option>)}
            </select>
          </div>
          <button type="button" className="chess-button primary" onClick={() => setImporting(true)}><FilePlus size={16} /> Import PGN</button>
        </div>
        <details className="pubapi-import">
          <summary>More filters</summary>
          <div className="library-filters review-library-filters">
            <label>Analysis <select className="chess-field" value={filters.analysisState}
              onChange={(event) => filter('analysisState', event.target.value)}>
              <option value="">Any analysis state</option>
              {Object.entries(analysisLabels).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
            </select></label>
            <label>Player <input className="chess-field" maxLength={100} value={filters.player}
              onChange={(event) => filter('player', event.target.value)} /></label>
            <label>Color <select className="chess-field" disabled={!filters.player.trim()} value={filters.side}
              onChange={(event) => filter('side', event.target.value)}>
              <option value="">Either</option><option value="white">White</option><option value="black">Black</option>
            </select></label>
            <label>From <input className="chess-field" type="date" value={filters.dateFrom}
              onChange={(event) => filter('dateFrom', event.target.value)} /></label>
            <label>To <input className="chess-field" type="date" value={filters.dateTo}
              onChange={(event) => filter('dateTo', event.target.value)} /></label>
            <label>Min rating <input className="chess-field" type="number" min={1} max={5000} value={filters.minRating || ''}
              onChange={(event) => filter('minRating', event.target.valueAsNumber || 0)} /></label>
            <label>Max rating <input className="chess-field" type="number" min={1} max={5000} value={filters.maxRating || ''}
              onChange={(event) => filter('maxRating', event.target.valueAsNumber || 0)} /></label>
            <label>Chess.com game type <select className="chess-field" value={filters.timeClass}
              onChange={(event) => filter('timeClass', event.target.value)}>
              <option value="">All types</option>
              {['bullet', 'blitz', 'rapid', 'daily'].map((type) => <option key={type} value={type}>{type}</option>)}
            </select></label>
          </div>
        </details>
        <ChessComImport state={chessCom} />
        {notice && <p className="chess-message success" role="status">{notice}</p>}
        {deletedCount > 0 && <p className="chess-message success" role="status">{message(language, 'libraryDeleted', { count: deletedCount })}</p>}
        {error && <p className="chess-message error" role="alert">{error}</p>}
        {loading && <p className="library-loading" role="status">Loading games…</p>}
        {!loading && !error && selectedGames.length > 0 &&
          <button className="chess-button library-delete-action" type="button" onClick={() => { setDeleteError(''); setDeleteSelection(selectedGames) }}>
            {message(language, 'libraryDeleteAction', { count: selectedGames.length })}
          </button>}
        {!loading && !error && page && (page.games.length ? (
          <ul className="game-list">
            {page.games.map((game) => (
              <li key={game.id}>
                <input type="checkbox" checked={selectedGames.includes(game.id)}
                  aria-label={message(language, 'librarySelectGame', { white: game.white, black: game.black })}
                  onChange={(event) => {
                    const checked = event.currentTarget.checked
                    setSelectedGames((ids) => checked ? [...ids, game.id] : ids.filter((id) => id !== game.id))
                  }} />
                <a className="game-row" href={'#analysis/' + game.id}>
                  <div className="game-player-line">
                    <span className="game-player"><span className="side-marker white-side" />{game.white === '?' ? 'Unknown White' : game.white}</span>
                    <span className="game-player"><span className="side-marker black-side" />{game.black === '?' ? 'Unknown Black' : game.black}</span>
                  </div>
                  <span className="game-event">{[game.event === '?' ? '' : game.event, game.playedOn.match(/^\?+(?:\.\?+)*$/) ? '' : game.playedOn].filter(Boolean).join(' · ') || 'Local game'}</span>
                  <span className="game-result">
                    {resultNames[game.result as keyof typeof resultNames]}
                    {analysisLabels[game.analysisState] && <small>{analysisLabels[game.analysisState]}</small>}
                  </span>
                  <ArrowUpRight size={17} aria-hidden="true" />
                </a>
                {moveClassifications && game.analysisState === 'saved' && <SavedGameMoments gameId={game.id} />}
              </li>
            ))}
          </ul>
        ) : (
          <div className="library-empty">
            <span className="tile-icon"><LibraryBig size={21} aria-hidden="true" /></span>
            <h2>{filtered ? 'No matching games' : 'No games yet'}</h2>
            <p>{filtered ? 'Try a different search or result filter.' : 'Import a PGN file or paste PGN from your clipboard.'}</p>
          </div>
        ))}
        {!loading && !error && page && (offset > 0 || page.hasMore) && (
          <div className="library-pagination">
            <button className="chess-button" type="button" disabled={!offset} onClick={() => { refresh(); setOffset(offset - pageSize) }}>
              <ChevronLeft size={16} /> Previous
            </button>
            <span>Page {offset / pageSize + 1}</span>
            <button className="chess-button" type="button" disabled={!page.hasMore} onClick={() => { refresh(); setOffset(offset + pageSize) }}>
              Next <ChevronRight size={16} />
            </button>
          </div>
        )}
      </section>
      {deleteSelection && <Dialog title={message(language, 'libraryDeleteTitle')} onClose={() => { if (!deleting) setDeleteSelection(undefined) }}>
        <p>{message(language, 'libraryDeleteWarning', { count: deleteSelection.length })}</p>
        {deleteError && <p className="chess-message error" role="alert">{message(language, 'libraryDeleteFailed')} {deleteError}</p>}
        <footer className="dialog-actions">
          <button className="chess-button" type="button" autoFocus disabled={deleting} onClick={() => setDeleteSelection(undefined)}>
            {message(language, 'labCancel')}
          </button>
          <button className="chess-button" type="button" disabled={deleting} onClick={() => void removeSelected()}>
            {message(language, deleting ? 'libraryDeleting' : 'libraryDeleteConfirm')}
          </button>
        </footer>
      </Dialog>}
      {importing && <NotationDialog kind="PGN" onClose={() => setImporting(false)} onImport={async (text) => {
        const imported = await storePGN(text)
        setNotice(importMessage(imported.result))
        setDeletedCount(0)
        setOffset(0)
        refresh()
        setRevision((revision) => revision + 1)
      }} />}
    </>
  )
}
