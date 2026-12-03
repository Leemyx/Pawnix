import { useEffect, useMemo, useState } from 'react'
import { ArrowUpRight, BarChart3, BookOpen, Target } from 'lucide-react'
import { OpeningGames, PlayerProfile, PlayerStatistics, RefreshRatings, SavedRatings, TrainingHistory, TrainingPlan, TrainingStats } from '../../wailsjs/go/main/App'
import type { intelligence, pubapi, storage } from '../../wailsjs/go/models'
import { openingLines, summarizeOpenings, type OpeningGame } from './openings'
import { errorMessage } from './study'
import { dateSince, ratingBounds, ratingCategories, resultRate } from './statisticsModel'

const caption = (value: string) => value[0].toUpperCase() + value.slice(1)
const percent = (value?: number | null) => value == null ? '—' : value.toFixed(1) + '%'
const dayLabel = (date: string) => date.replaceAll('.', '-')

function ResultRow({ row }: { row: storage.SideResults }) {
  const total = row.wins + row.draws + row.losses
  const rates = [row.wins, row.draws, row.losses].map((count) => count / total * 100)
  return <div className="result-row">
    <div className="card-line"><strong>{row.side === 'w' ? 'White' : 'Black'}</strong><span>{total} games · {percent(resultRate(row.wins, row.draws, row.losses))} score</span></div>
    <div className="result-bar" aria-hidden="true">
      {rates.map((rate, index) => <span key={index} style={{ flexBasis: rate + '%' }} />)}
    </div>
    <div className="result-legend">
      {['Wins', 'Draws', 'Losses'].map((label, index) => <span key={label}>{label} {percent(rates[index])}</span>)}
    </div>
  </div>
}

function RatingHistory({ points, selectedClass }: { points: storage.RatingPoint[]; selectedClass: string }) {
  const available = ratingCategories.filter((value) => points.some((point) => point.timeClass === value))
  const [category, setCategory] = useState('')
  const [activeID, setActiveID] = useState<number>()
  const timeClass = selectedClass || (available.find((value) => value === category) ?? available[0])
  const series = points.filter((point) => point.timeClass === timeClass)
  const bounds = ratingBounds(series)
  const active = series.find((point) => point.gameId === activeID) ?? series.at(-1)
  return <section className="panel insight-card">
    <div className="card-line">
      <h2><BarChart3 size={17} aria-hidden="true" /> Rating history</h2>
      {available.length > 1 && !selectedClass && <select className="chess-field compact-field" aria-label="Rating history category" value={timeClass}
        onChange={(event) => { setCategory(event.target.value); setActiveID(undefined) }}>
        {available.map((value) => <option key={value} value={value}>{caption(value)}</option>)}
      </select>}
    </div>
    {bounds && active ? <>
      <div className="chart-selection">
        <div><strong>{active.elo}</strong><span>{caption(timeClass)} · {dayLabel(active.date)}</span></div>
        <a className="text-link" href={'#analysis/' + active.gameId}>Open game <ArrowUpRight size={14} aria-hidden="true" /></a>
      </div>
      <div className="rating-chart">
        <div className="chart-scale" aria-hidden="true"><span>{bounds.high}</span><span>{bounds.low}</span></div>
        <div className="rating-bars" aria-label="Select a game to inspect its recorded rating">
          {series.map((point) => <button key={point.gameId} type="button" aria-pressed={point.gameId === active.gameId}
            tabIndex={point.gameId === active.gameId ? 0 : -1} aria-label={dayLabel(point.date) + ', rating ' + point.elo}
            title={dayLabel(point.date) + ' · ' + point.elo} onClick={() => setActiveID(point.gameId)}
            onKeyDown={(event) => {
              const delta = event.key === 'ArrowLeft' ? -1 : event.key === 'ArrowRight' ? 1 : 0
              if (!delta) return
              event.preventDefault()
              const index = series.findIndex((item) => item.gameId === point.gameId)
              const next = series[index + delta]
              if (!next) return
              setActiveID(next.gameId)
              const button = delta < 0 ? event.currentTarget.previousElementSibling : event.currentTarget.nextElementSibling
              if (button instanceof HTMLElement) button.focus()
            }}><span style={{ height: (8 + 92 * (point.elo - bounds.low) / (bounds.high - bounds.low)) + '%' }} /></button>)}
        </div>
      </div>
      <div className="chart-dates"><span>{dayLabel(series[0].date)}</span><span>{dayLabel(series.at(-1)!.date)}</span></div>
      <p className="card-note">Recorded PGN ratings from up to 60 imported games per time control.</p>
    </> : <p className="empty-inline">Import dated Chess.com games with Elo tags to see a rating history.</p>}
  </section>
}

function OpeningPerformance({ games, player }: { games: OpeningGame[]; player: string }) {
  const [side, setSide] = useState<'w' | 'b'>('w')
  const rows = useMemo(() => [...summarizeOpenings(games, side)]
    .filter(([id, result]) => id && result.games.length >= 2)
    .map(([id, result]) => ({ id, name: openingLines.find((line) => line.id === id)!.name, result, rate: resultRate(result.wins, result.draws, result.losses)! }))
    .sort((a, b) => b.rate - a.rate || b.result.games.length - a.result.games.length || a.name.localeCompare(b.name)), [games, side])
  const leading = rows[0]
  const trailing = rows.length > 1 ? rows.at(-1) : undefined
  return <section className="panel insight-card">
    <div className="card-line"><h2><BookOpen size={17} aria-hidden="true" /> Opening results</h2>
      <select className="chess-field compact-field" aria-label="Opening results side" value={side} onChange={(event) => setSide(event.target.value === 'b' ? 'b' : 'w')}>
        <option value="w">White</option><option value="b">Black</option>
      </select>
    </div>
    {leading ? <div className="opening-results">
      {[leading, trailing].map((row, index) => row && <div key={row.id}>
        <span>{index === 0 ? 'Highest score' : 'Lowest score'}</span>
        <strong>{row.name}</strong>
        <span>{percent(row.rate)} · {row.result.games.length} games</span>
      </div>)}
    </div> : <p className="empty-inline">At least two games in a catalog opening are needed to compare results.</p>}
    <p className="card-note">Up to 40 recent completed games for {player}, independent of the report filters.</p>
    <a className="text-link" href="#openings">Study openings <ArrowUpRight size={14} aria-hidden="true" /></a>
  </section>
}

function CurrentRatings({ username, contact }: { username: string; contact: string }) {
  const [snapshot, setSnapshot] = useState<pubapi.RatingSnapshot>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  useEffect(() => {
    if (!username) return
    let active = true
    void SavedRatings(username).then((stored) => { if (active && stored) setSnapshot(stored) })
      .catch((cause: unknown) => { if (active) setError(errorMessage(cause)) })
    return () => { active = false }
  }, [username])
  async function refresh() {
    setBusy(true)
    setError('')
    try { setSnapshot(await RefreshRatings(username, contact)) }
    catch (cause) { setError(errorMessage(cause)) }
    finally { setBusy(false) }
  }
  return <section className="panel insight-card">
    <div className="card-line"><h2>Chess.com ratings</h2>
      {username && <button className="chess-button" type="button" disabled={busy} onClick={() => void refresh()}>{busy ? 'Refreshing…' : 'Refresh ratings'}</button>}
    </div>
    {snapshot ? <>
      <dl className="rating-summary">{ratingCategories.map((value) => <div key={value}>
        <dt>{caption(value)}</dt><dd>{snapshot.ratings.find((rating) => rating.category === value)?.value ?? '—'}</dd>
      </div>)}</dl>
      <p className="card-note">{snapshot.username} · Retrieved {new Date(snapshot.fetchedAt).toLocaleString()}</p>
    </> : <p className="empty-inline">{username ? 'Refresh to retrieve public ratings. Saved ratings are available offline.' : 'Set a Chess.com username in My Games to retrieve ratings.'}</p>}
    {error && <p className="chess-message error" role="alert">{error}</p>}
  </section>
}

function PracticeInsights({ player }: { player: string }) {
  const [profile, setProfile] = useState<intelligence.PlayerProfile>()
  const [training, setTraining] = useState<{ stats: storage.TrainingStats; plan: storage.TrainingPlan }>()
  const [history, setHistory] = useState<storage.TrainingHistory>()
  const [historyError, setHistoryError] = useState('')
  useEffect(() => {
    let active = true
    void PlayerProfile().then((value) => { if (active && value) setProfile(value) }).catch(() => {})
    void Promise.all([TrainingStats(), TrainingPlan()]).then(([stats, plan]) => {
      if (active) setTraining({ stats, plan })
    }).catch(() => {})
    void TrainingHistory().then((value) => { if (active) setHistory(value) })
      .catch((cause: unknown) => { if (active) setHistoryError(errorMessage(cause)) })
    return () => { active = false }
  }, [])
  const priorities = profile?.player.toLowerCase() === player.toLowerCase() ? profile.weaknesses.filter((item) => item.priority > 0) : []
  return <div className="dashboard-columns">
    <section className="panel insight-card">
      <h2>Recurring weaknesses</h2>
      {priorities.length ? <ul className="skill-list">
        {priorities.map((item) => <li key={item.category}><strong>{item.label}</strong><span>{item.count} across {item.games} games</span></li>)}
      </ul> : <p className="empty-inline">View or generate a player profile to see recurring patterns.</p>}
      <a className="text-link" href="#profile">Open Player Profile <ArrowUpRight size={14} aria-hidden="true" /></a>
    </section>
    <section className="panel insight-card">
      <h2>Training progress</h2>
      {training && (training.stats.attempts > 0 || training.stats.revealed > 0)
        ? <p className="empty-inline">{training.stats.attempts > 0 && `${training.stats.correct} correct of ${training.stats.attempts} attempts · `}
          {training.plan.today} reviews today · {training.plan.skills.reduce((count, skill) => count + skill.mastered, 0)} mastered</p>
        : <p className="empty-inline">Complete exercises in Daily Training to track practice.</p>}
      {training && (training.stats.independent > 0 || training.stats.assisted > 0 || training.stats.revealed > 0) &&
        <p>{training.stats.independent} solved independently · {training.stats.assisted} solved with help or retries · {training.stats.revealed} answers revealed</p>}
      {training && training.stats.unclassified > 0 &&
        <p className="card-note">{training.stats.unclassified} older correct {training.stats.unclassified === 1 ? 'answer has' : 'answers have'} no assistance record.</p>}
      {history && [history.recent, history.previous].some((period) => period.attempts > 0 || period.revealed > 0) &&
        <div className="table-scroll training-history"><table>
          <caption>Practice by period</caption>
          <thead><tr><th scope="col">Period</th><th scope="col">Attempts</th><th scope="col">Independent</th><th scope="col">With help</th><th scope="col">Revealed</th></tr></thead>
          <tbody>{([['Last 14 days', history.recent], ['Previous 14 days', history.previous]] as const).map(([label, period]) =>
            <tr key={label}><th scope="row">{label}</th><td>{period.attempts}</td>
              <td>{period.independent}</td><td>{period.assisted}</td><td>{period.revealed}</td></tr>)}</tbody>
        </table></div>}
      {historyError && <p role="alert">Could not load practice history. {historyError}</p>}
      <p className="card-note">Training totals for this device.</p>
      <a className="text-link" href="#training">Open Daily Training <ArrowUpRight size={14} aria-hidden="true" /></a>
    </section>
  </div>
}

export function StatisticsView({ username, contact, importRevision }: { username: string; contact: string; importRevision: number }) {
  const [player, setPlayer] = useState(username || 'You')
  const [side, setSide] = useState('')
  const [timeClass, setTimeClass] = useState('')
  const [period, setPeriod] = useState(0)
  const [filter, setFilter] = useState<storage.StatisticsFilter>({ player, side, timeClass, since: '' })
  const [report, setReport] = useState<storage.Statistics>()
  const [opening, setOpening] = useState<OpeningGame[]>()
  const [error, setError] = useState('')
  const [openingError, setOpeningError] = useState('')
  useEffect(() => {
    if (username) return
    let active = true
    void PlayerProfile().then((profile) => {
      if (active && profile?.player) {
        setPlayer((name) => name === 'You' ? profile.player : name)
        setFilter((draft) => draft.player === 'You' ? { ...draft, player: profile.player } : draft)
      }
    }).catch(() => {})
    return () => { active = false }
  }, [username])
  useEffect(() => {
    let active = true
    setReport(undefined)
    setError('')
    void PlayerStatistics(filter).then((stats) => { if (active) setReport(stats) })
      .catch((cause: unknown) => { if (active) setError(errorMessage(cause)) })
    return () => { active = false }
  }, [filter, importRevision])
  useEffect(() => {
    let active = true
    setOpening(undefined)
    setOpeningError('')
    void OpeningGames(filter.player).then((games) => { if (active) setOpening(games ?? []) })
      .catch((cause: unknown) => { if (active) setOpeningError(errorMessage(cause)) })
    return () => { active = false }
  }, [filter.player, importRevision])
  const games = report?.sides.reduce((sum, row) => sum + row.wins + row.draws + row.losses, 0) ?? 0
  return <div className="dashboard-stack">
    <form className="panel dashboard-filters" onSubmit={(event) => {
      event.preventDefault()
      setFilter({ player: player.trim(), side, timeClass, since: dateSince(period) })
    }}>
      <label>Player<input className="chess-field" required maxLength={100} value={player} onChange={(event) => setPlayer(event.target.value)} /></label>
      <label>Color<select className="chess-field" value={side} onChange={(event) => setSide(event.target.value)}>
        <option value="">Both colors</option><option value="w">White</option><option value="b">Black</option>
      </select></label>
      <label>Time control<select className="chess-field" value={timeClass} onChange={(event) => setTimeClass(event.target.value)}>
        <option value="">All controls</option>{ratingCategories.map((value) => <option key={value} value={value}>{caption(value)}</option>)}
      </select></label>
      <label>Period<select className="chess-field" value={period} onChange={(event) => setPeriod(Number(event.target.value))}>
        <option value={0}>All dates</option><option value={30}>Last 30 days</option><option value={90}>Last 90 days</option><option value={365}>Last year</option>
      </select></label>
      <button className="chess-button primary" disabled={!player.trim()}>Apply filters</button>
    </form>
    {error && <p className="chess-message error" role="alert">{error}</p>}
    {!report && !error && <p className="empty-inline" role="status">Loading local statistics…</p>}
    {report && <section aria-label={'Statistics for ' + filter.player}>
      {games === 0 ? <div className="panel empty-inline">
        No completed games match these filters. <a className="text-link" href="#games">Open My Games</a>
      </div> : <>
        <dl className="metric-grid report-metrics">
          <div className="panel metric"><dt>Completed games</dt><dd>{games}</dd></div>
          <div className="panel metric"><dt>Fully analyzed</dt><dd>{report.overall.games} <small>of {games}</small></dd></div>
          <div className="panel metric"><dt>Move precision</dt><dd>{percent(report.overall.precision)}</dd></div>
          <div className="panel metric"><dt>Blunder rate</dt><dd>{report.overall.moves ? percent(100 * report.overall.blunders / report.overall.moves) : '—'}</dd></div>
        </dl>
        <div className="dashboard-columns report-grid">
          <section className="panel insight-card"><h2><Target size={17} aria-hidden="true" /> Results by color</h2>{report.sides.map((row) => <ResultRow key={row.side} row={row} />)}</section>
          <RatingHistory points={report.ratings} selectedClass={filter.timeClass} />
        </div>
        <section className="panel insight-card phase-card">
          <h2>Performance by phase</h2>
          {report.coverage.nextGameId > 0 && <div className="card-line">
            <span>{games - report.overall.games} awaiting full analysis
              {report.coverage.inProgress > 0 && ` · ${report.coverage.inProgress} with saved progress`}</span>
            <a className="text-link" href={'#analysis/' + report.coverage.nextGameId}>Open next game <ArrowUpRight size={14} aria-hidden="true" /></a>
          </div>}
          {report.overall.moves ? <>
            <div className="table-scroll"><table><thead><tr><th scope="col">Phase</th><th scope="col">Moves</th><th scope="col">Precision</th><th scope="col">Blunders</th></tr></thead>
              <tbody>{['opening', 'middlegame', 'endgame'].flatMap((phase) => {
                const row = report.phases.find((item) => item.phase === phase)
                return row ? [<tr key={phase}><th scope="row">{caption(phase)}</th><td>{row.moves}</td><td>{percent(row.precision)}</td>
                  <td>{row.blunders} · {percent(100 * row.blunders / row.moves)}</td></tr>] : []
              })}</tbody></table></div>
            <p className="card-note">Precision weights each move with a comparable centipawn score. Blunder rate uses all reviewed moves.</p>
          </> : <p className="empty-inline">Run a completed-game analysis in Analysis Lab to add move statistics.</p>}
        </section>
      </>}
    </section>}
    <div className="dashboard-columns">
      <CurrentRatings key={username} username={username} contact={contact} />
      {opening && <OpeningPerformance games={opening} player={filter.player} />}
      {openingError && <p className="chess-message error" role="alert">{openingError}</p>}
    </div>
    <PracticeInsights player={filter.player} />
    <p className="card-note">Chess Nexus is an independent application. Public rating data is provided by Chess.com.</p>
  </div>
}
