import { useEffect, useState } from 'react'
import { ArrowUpRight, ChevronLeft, ChevronRight, FilePlus, LibraryBig, Search } from 'lucide-react'
import { ListGames } from '../../wailsjs/go/main/App'
import type { storage } from '../../wailsjs/go/models'
import { NotationDialog } from './NotationDialog'
import { errorMessage } from './study'
import { importMessage, storePGN } from './library'

const pageSize = 40
const resultNames = { '1-0': 'White won', '0-1': 'Black won', '1/2-1/2': 'Draw', '*': 'Unfinished' }

export function MyGames() {
  const [search, setSearch] = useState('')
  const [result, setResult] = useState('')
  const [offset, setOffset] = useState(0)
  const [page, setPage] = useState<storage.GamePage>()
  const [revision, setRevision] = useState(0)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [loading, setLoading] = useState(true)
  const [importing, setImporting] = useState(false)

  useEffect(() => {
    let active = true
    const timer = window.setTimeout(() => {
      ListGames(search, result, offset).then(
        (data) => { if (active) setPage(data) },
        (cause: unknown) => { if (active) setError(errorMessage(cause)) },
      ).finally(() => { if (active) setLoading(false) })
    }, search ? 140 : 0)
    return () => { active = false; window.clearTimeout(timer) }
  }, [search, result, offset, revision])

  function refresh() {
    setLoading(true)
    setError('')
  }

  return (
    <>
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
        {notice && <p className="chess-message success" role="status">{notice}</p>}
        {error && <p className="chess-message error" role="alert">{error}</p>}
        {loading && <p className="library-loading" role="status">Loading games…</p>}
        {!loading && !error && page && (page.games.length ? (
          <ul className="game-list">
            {page.games.map((game) => (
              <li key={game.id}>
                <a className="game-row" href={'#analysis/' + game.id}>
                  <div className="game-player-line">
                    <span className="game-player"><span className="side-marker white-side" />{game.white === '?' ? 'Unknown White' : game.white}</span>
                    <span className="game-player"><span className="side-marker black-side" />{game.black === '?' ? 'Unknown Black' : game.black}</span>
                  </div>
                  <span className="game-event">{[game.event === '?' ? '' : game.event, game.playedOn.match(/^\?+(?:\.\?+)*$/) ? '' : game.playedOn].filter(Boolean).join(' · ') || 'Local game'}</span>
                  <span className="game-result">{resultNames[game.result as keyof typeof resultNames]}</span>
                  <ArrowUpRight size={17} aria-hidden="true" />
                </a>
              </li>
            ))}
          </ul>
        ) : (
          <div className="library-empty">
            <span className="tile-icon"><LibraryBig size={21} aria-hidden="true" /></span>
            <h2>{search || result ? 'No matching games' : 'No games yet'}</h2>
            <p>{search || result ? 'Try a different search or result filter.' : 'Import a PGN file or paste PGN from your clipboard.'}</p>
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
      {importing && <NotationDialog kind="PGN" onClose={() => setImporting(false)} onImport={async (text) => {
        const imported = await storePGN(text)
        setNotice(importMessage(imported.result))
        setOffset(0)
        refresh()
        setRevision((revision) => revision + 1)
      }} />}
    </>
  )
}
