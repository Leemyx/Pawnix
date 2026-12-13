import { MoveToken, MoveLine } from './MovePreview'
import { useEffect, useRef, useState } from 'react'
import { GamePGN, GeneratePlayerProfile, PlayerProfile as LoadPlayerProfile } from '../../wailsjs/go/main/App'
import type { intelligence } from '../../wailsjs/go/models'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { errorMessage, importPGN } from './study'
import { useStudyTask } from './useStudyTask'

function exampleRoot(example: intelligence.ProfileExample) {
  let pending: Promise<string | undefined> | undefined
  return () => pending ??= GamePGN(example.gameId).then(pgn => {
    const move = importPGN(pgn)[0]?.moves[example.ply]
    return move?.san === example.played ? move.before : undefined
  }).catch(() => { pending = undefined; return undefined })
}

function WeaknessDetails({ item }: { item: intelligence.Weakness }) {
  const unit = item.category === 'time_pressure' ? 'clock-covered decisions' : 'analyzed decisions'
  return (
    <>
      <p>{item.count} {item.count === 1 ? 'incident' : 'incidents'} in {item.games} {item.games === 1 ? 'game' : 'games'}
        {' · '}{item.rate.toFixed(1)} per 100 {unit}
        {item.count > 0 && <> · Severity {item.severity.toFixed(1)}/3 · {item.confidence}</>}
      </p>
      {item.previousRate != null && <p>Previous window {item.previousRate.toFixed(1)} per 100 {unit}
        {' · Change '}{(item.rate - item.previousRate).toLocaleString(undefined, { maximumFractionDigits: 1, signDisplay: 'exceptZero' })}</p>}
      {item.count > 0 && <p>{item.practice}</p>}
      {item.examples.length > 0 && <ul className="profile-examples">{item.examples.map((example) => {
        const fen = exampleRoot(example)
        return <li key={example.gameId}>
          <a href={'#analysis/' + example.gameId + '/' + example.ply}>Open game · half-move {example.ply + 1}</a>
          <span><MoveToken fen={fen}>{example.played}</MoveToken> → <MoveToken fen={fen}>{example.best}</MoveToken> · {example.mateSwing ? 'Forced-mate swing' : example.lossCp + ' cp lost'} · Depth {example.depth}</span>
          <span>{example.evidence}</span>
          {example.line.length > 0 && <span><MoveLine fen={fen} line={example.line} /></span>}
        </li>
      })}</ul>}
    </>
  )
}

type Progress = { game: number; games: number; move: number; moves: number }
const emptyProgress: Progress = { game: 0, games: 0, move: 0, moves: 0 }

export function PlayerProfileView({ defaultPlayer, stockfishReady }: { defaultPlayer: string; stockfishReady: boolean }) {
  const [player, setPlayer] = useState(defaultPlayer)
  const [saved, setSaved] = useState<intelligence.PlayerProfile>()
  const [loadError, setLoadError] = useState('')
  const [loading, setLoading] = useState(true)
  const [progress, setProgress] = useState(emptyProgress)
  const progressId = useRef<string | undefined>(undefined)
  const task = useStudyTask<intelligence.PlayerProfile>()
  const report = task.result ?? saved

  useEffect(() => {
    let active = true
    LoadPlayerProfile().then((profile) => {
      if (active && profile) {
        setSaved(profile)
        setPlayer(profile.player)
      }
    }).catch((cause: unknown) => {
      if (active) setLoadError(errorMessage(cause))
    }).finally(() => {
      if (active) setLoading(false)
    })
    return () => { active = false }
  }, [])

  useEffect(() => {
    if (task.result) setSaved(task.result)
  }, [task.result])

  function generate() {
    const name = player.trim()
    if (!name) return
    setProgress(emptyProgress)
    setLoadError('')
    void task.run(async (id) => {
      progressId.current = id
      const off = EventsOn('chess:player-profile:' + id, (next: Progress) => {
        if (progressId.current === id) setProgress(next)
      })
      try {
        return await GeneratePlayerProfile(id, name)
      } finally {
        off()
        if (progressId.current === id) progressId.current = undefined
      }
    })
  }

  const priorities = report?.weaknesses.filter((item) => item.priority > 0) ?? []

  return (
    <div className="settings-stack player-profile">
      <section className="panel notation-panel">
        <form onSubmit={(event) => { event.preventDefault(); generate() }} className="notation-actions">
          <label>Player in My Games
            <input className="chess-field" required maxLength={100} value={player} disabled={task.busy || loading}
              onChange={(event) => setPlayer(event.target.value)} />
          </label>
          <button className="chess-button primary" disabled={task.busy || loading || !stockfishReady || !player.trim()}>
            {report ? 'Refresh profile' : 'Analyze games'}
          </button>
          {task.busy && <button className="chess-button" type="button" onClick={() => {
            progressId.current = undefined
            task.cancel()
          }}>Cancel</button>}
        </form>
        {!stockfishReady && <p>Set up Stockfish in Settings to analyze games.</p>}
        {task.busy && <p role="status">{progress.games
          ? 'Game ' + progress.game + ' of ' + progress.games + (progress.moves ? ' · Move ' + progress.move + ' of ' + progress.moves : '')
          : 'Reading completed games…'}</p>}
        {(task.error || loadError) && <p className="chess-message error" role="alert">{task.error || loadError}</p>}
      </section>
      {report && <>
        <section className="panel notation-panel">
          <h2>{report.player}</h2>
          <p>Recent window · {report.recent.games}/20 completed games · {report.recent.decisions} comparable decisions of {report.recent.moves} reviewed moves</p>
          <p>Previous window · {report.previous.games}/20 completed games · {report.previous.decisions} comparable decisions</p>
          <p>Clock coverage · {report.recent.timed} decisions across {report.recent.timedGames} recent games</p>
          {(report.recent.games < 20 || report.previous.games < 20) && <p>Trend comparisons require two full windows of 20 games.</p>}
        </section>
        <section className="panel notation-panel">
          <h2>Training priorities</h2>
          {priorities.length ? <ol className="profile-priorities">{priorities.map((item) =>
            <li key={item.category}><h3>{item.label}</h3><WeaknessDetails item={item} /></li>,
          )}</ol> : <p>No pattern appeared in two or more games with sufficient evidence.</p>}
        </section>
        {report.weaknesses.some((item) => !item.priority) && <section className="panel notation-panel">
          <h2>Other observations</h2>
          {report.weaknesses.filter((item) => !item.priority).map((item) =>
            <details key={item.category}><summary>{item.label}</summary><WeaknessDetails item={item} /></details>,
          )}
        </section>}
      </>}
    </div>
  )
}
