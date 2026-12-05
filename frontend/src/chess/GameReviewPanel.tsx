import { useEffect, useRef, useState } from 'react'
import type { Color, Move } from 'chess.js'
import { LoadSavedGameReview, ReviewSavedGame, SaveGameMistakeExercise, SavedGameReviewProgress } from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { explainScore, formatScore, reviewEvidenceDepth, whiteShare } from './enginePresentation'
import { reviewMoments } from './reviewMoments'
import { useStudyTask } from './useStudyTask'
import { errorMessage, replaySAN } from './study'
import { ContinuationDialog } from './ContinuationDialog'
import { classificationLabel, classificationName } from './MoveClassification'
import { usePreferences } from '../preferencesContext'

type CompletedReview = { gameId: number; review: Awaited<ReturnType<typeof ReviewSavedGame>> }

export function useGameReview(gameId?: number) {
  const task = useStudyTask<CompletedReview>()
  const [stored, setStored] = useState<{ gameId: number; result?: CompletedReview; error?: string }>()
  useEffect(() => {
    if (gameId === undefined) {
      setStored(undefined)
      return
    }
    let current = true
    void LoadSavedGameReview(gameId).then((review) => {
      if (current) setStored({ gameId, result: review ? { gameId, review } : undefined })
    }).catch((cause: unknown) => {
      if (current) setStored({ gameId, error: errorMessage(cause) })
    })
    return () => { current = false }
  }, [gameId])

  useEffect(() => {
    const result = task.result
    if (result) {
      setStored((previous) => previous?.gameId === result.gameId ? { gameId: result.gameId, result } : previous)
    }
  }, [task.result])

  const matching = stored?.gameId === gameId ? stored : undefined
  return { ...task, loadingSaved: gameId !== undefined && !matching,
    result: matching?.result, error: task.error || matching?.error }
}

const practiceClasses = new Set(['Blunder', 'Mistake', 'Missed Opportunity', 'Missed Brilliance'])

function SaveMistakeControl({ gameId, ply, stockfishReady }: { gameId: number; ply: number; stockfishReady: boolean }) {
  const task = useStudyTask<Awaited<ReturnType<typeof SaveGameMistakeExercise>>>()
  return <div className="review-moments">
    <div className="coordinate-actions">
      <button className="chess-button" type="button" disabled={!stockfishReady || task.busy || Boolean(task.result)}
        onClick={() => void task.run((id) => SaveGameMistakeExercise(id, gameId, ply - 1))}>Save as exercise</button>
      {task.busy && <button className="chess-button" type="button" onClick={task.cancel}>Cancel</button>}
    </div>
    {task.busy && <p role="status">Verifying this move for practice…</p>}
    {task.error && <p role="alert">{task.error}</p>}
    {task.result && <p role="status">Saved to <a href="#training">Daily Training</a> under Best.</p>}
  </div>
}

export function GameReviewPanel({ gameId, gameMoves, ply, onJump, perspective, orientation, task, stockfishReady, autoStart = false }: {
  gameId: number
  gameMoves: readonly Move[]
  ply: number
  onJump: (ply: number) => void
  perspective: Color
  orientation: Color
  task: ReturnType<typeof useGameReview>
  stockfishReady: boolean
  autoStart?: boolean
}) {
  const { preferences: { language } } = usePreferences()
  const [progress, setProgress] = useState({ done: 0, total: 0 })
  const [savedProgress, setSavedProgress] = useState<{ done: number; error?: string }>()
  const [continuation, setContinuation] = useState<{ moves: Move[]; title: string }>()
  const { busy, cancel } = task
  const result = task.result?.gameId === gameId ? task.result.review : undefined
  const selected = result?.moves[ply - 1]
  const played = selected?.Played
  const best = selected?.Best
  const depth = played && best ? reviewEvidenceDepth(played.Depth, best.Depth, result?.source?.options) : undefined
  const reviewedPosition = gameMoves[ply - 1]?.before
  const bestReplay = reviewedPosition && best && replaySAN(reviewedPosition, best.UCI, best.Variation)
  const playedReplay = reviewedPosition && played && played.UCI !== best?.UCI &&
    replaySAN(reviewedPosition, played.UCI, played.Variation)
  const autoStarted = useRef(false)

  useEffect(() => () => cancel(), [])

  useEffect(() => {
    setSavedProgress(undefined)
    if (!stockfishReady || busy) return
    let current = true
    void SavedGameReviewProgress(gameId).then((done) => {
      if (current) setSavedProgress({ done })
    }).catch((cause: unknown) => {
      if (current) setSavedProgress({ done: 0, error: errorMessage(cause) })
    })
    return () => { current = false }
  }, [gameId, stockfishReady, busy])

  function start() {
    setProgress({ done: 0, total: 0 })
    void task.run(async (id) => {
      const off = EventsOn('chess:game-review:' + id, setProgress)
      try {
        return { gameId, review: await ReviewSavedGame(id, gameId) }
      } finally {
        off()
      }
    })
  }

  useEffect(() => {
    if (autoStart && stockfishReady && !task.loadingSaved && !result && savedProgress?.done === 0 && !savedProgress.error && !autoStarted.current) {
      autoStarted.current = true
      start()
    }
  }, [autoStart, stockfishReady, result, task.loadingSaved, savedProgress])

  const graph = result?.moves.flatMap((review, index) => review.Played
    ? [{ x: (index + 1) / result.moves.length * 100, y: 100 - whiteShare(review.Played.Score) }] : [])
  const moments = result ? reviewMoments(result.moves) : []

  return (
    <section className="panel notation-panel" aria-label="Completed game analysis">
      <h2>Completed game analysis</h2>
      {busy ? <div className="notation-actions">
        <progress aria-label="Analyzed half-moves" value={progress.total ? progress.done : undefined} max={progress.total || 1} />
        <span role="status">{progress.done} / {progress.total || '…'} half-moves</span>
        <button className="chess-button" type="button" onClick={cancel}>Pause analysis</button>
      </div> : <button className="chess-button" type="button" onClick={start} disabled={!stockfishReady || task.loadingSaved || !savedProgress}>
        {savedProgress?.done ? 'Resume analysis' : result ? 'Reanalyze with Stockfish' : 'Analyze every move'}
      </button>}
      {!busy && Boolean(savedProgress?.done) &&
        <p role="status">Progress saved for {savedProgress?.done} of {gameMoves.length} half-moves.</p>}
      {!busy && savedProgress?.error && <p role="alert">Could not load saved progress. {savedProgress.error}</p>}
      {task.loadingSaved && <p role="status">Loading the saved review…</p>}
      {!stockfishReady && !result && !task.loadingSaved && <p>Set up Stockfish in Settings to run game analysis.</p>}
      {task.error && <p className="chess-message error" role="alert">{task.error}</p>}
      {result && graph && <>
        {result.source && <p className="engine-summary">Saved review · {result.source.engine || 'Stockfish'}</p>}
        {result.precision != null && <p>Precision {result.precision.toFixed(1)}% over {result.scoredPlies} half-moves with centipawn scores.</p>}
        <section className="review-moments" aria-label="Important moments">
          <h3>Important moments</h3>
          {moments.length ? <ul>{moments.map((moment) => {
            const move = gameMoves[moment.ply - 1]
            const number = move ? move.before.split(' ')[5] + (move.color === 'w' ? '. ' : '… ') : ''
            return <li key={moment.ply}>
              <button className="chess-button" type="button" aria-current={ply === moment.ply ? 'step' : undefined}
                onClick={() => onJump(moment.ply)}>
                {number}{moment.played} · {moment.label}
              </button>
            </li>
          })}</ul> : <p>No major mistakes or standout moves were identified in this review.</p>}
        </section>
        <div className="review-graph" onClick={(event) => {
          const bounds = event.currentTarget.getBoundingClientRect()
          onJump(Math.min(graph.length, Math.max(1, Math.round((event.clientX - bounds.left) / bounds.width * graph.length))))
        }}>
          <svg viewBox="0 0 100 100" preserveAspectRatio="none" role="img" aria-label="White advantage above the center line">
            <line x1="0" y1="50" x2="100" y2="50" stroke="currentColor" vectorEffect="non-scaling-stroke" opacity=".35" />
            <polyline points={graph.map(({ x, y }) => x + ',' + y).join(' ')} fill="none" stroke="currentColor"
              strokeWidth="2" vectorEffect="non-scaling-stroke" />
            {graph.map(({ x, y }, index) => <circle key={index} cx={x} cy={y} r={ply === index + 1 ? 2 : .65} fill="currentColor" />)}
          </svg>
        </div>
        <label className="review-move-picker">Reviewed move
          <select className="chess-field" value={ply} onChange={(event) => onJump(Number(event.target.value))}>
            <option value={0}>Starting position</option>
            {result.moves.map((review, index) => <option key={index} value={index + 1}>
              {index + 1}. {review.Played?.SAN} · {classificationName(review.Class, language)}
            </option>)}
          </select>
        </label>
        {selected && best && played && <div className="review-evidence">
          <strong>{classificationLabel(selected.Class, language, selected) ?? selected.Class}</strong>
          {(bestReplay || playedReplay) && <div className="coordinate-actions">
            {bestReplay && <button className="chess-button" type="button"
              onClick={() => setContinuation({ moves: bestReplay, title: 'Stockfish recommendation' })}>Replay recommended line</button>}
            {playedReplay && <button className="chess-button" type="button"
              onClick={() => setContinuation({ moves: playedReplay, title: 'Stockfish line for the played move' })}>Replay played line</button>}
          </div>}
          <details>
            <summary>Analysis evidence</summary>
            <p>Best before move {formatScore(best.Score, perspective)} · Played continuation {formatScore(played.Score, perspective)}</p>
            <p>{explainScore(played.Score, perspective)}{selected.LossCP != null ? ' · ' + selected.LossCP + ' cp lost' : ''}</p>
            <p>{depth}</p>
            <p>Best continuation {best.Variation.join(' ')}</p>
            {played.UCI !== best.UCI && <p>Played continuation {played.Variation.join(' ')}</p>}
            {selected.Exceptional && <p>{selected.Exceptional.SAN} · Brilliance {selected.Exceptional.Brilliance}/100</p>}
            {selected.DefensiveResource && <p>Stockfish found an exceptional defensive resource.</p>}
          </details>
          {practiceClasses.has(selected.Class) && <SaveMistakeControl key={ply} gameId={gameId} ply={ply} stockfishReady={stockfishReady} />}
        </div>}
      </>}
      {continuation && <ContinuationDialog {...continuation} orientation={orientation} onClose={() => setContinuation(undefined)} />}
    </section>
  )
}
