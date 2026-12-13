import { MoveLine, MoveToken } from './MovePreview'
import { useEffect, useRef, useState } from 'react'
import type { Color, Move } from 'chess.js'
import { LoadSavedGameReview, ReviewSavedGame, SaveGameMistakeExercise, SavedGameReviewProgress } from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { explainScore, reviewEvidenceDepth, whiteShare } from './enginePresentation'
import { reviewMoments } from './reviewMoments'
import { useStudyTask } from './useStudyTask'
import { errorMessage, replaySAN } from './study'
import { ContinuationDialog } from './ContinuationDialog'
import { MoveExplanationPanel } from './MoveClassification'
import { ClassificationSummary } from './ClassificationSummary'
import { usePreferences } from '../preferencesContext'
import { message } from '../localization'

type CompletedReview = { gameId: number; review: Awaited<ReturnType<typeof ReviewSavedGame>> }

export function useGameReview(gameId?: number) {
  const task = useStudyTask<CompletedReview>()
  const [fast, setFast] = useState(() => {
    try { return localStorage.getItem('pawnix.fastReview') === 'true' } catch { return false }
  })
  function chooseFast(enabled: boolean) {
    setFast(enabled)
    try { localStorage.setItem('pawnix.fastReview', String(enabled)) } catch { /* Session only. */ }
  }
  const [progress, setProgress] = useState({ done: 0, total: 0 })

  function start() {
    if (gameId === undefined || task.busy) return
    setProgress({ done: 0, total: 0 })
    void task.run(async (id) => {
      const off = EventsOn('chess:game-review:' + id, setProgress)
      try {
        return { gameId, review: await ReviewSavedGame(id, gameId, fast) }
      } finally {
        off()
      }
    })
  }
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
  return { ...task, start, progress, fast, chooseFast, loadingSaved: gameId !== undefined && !matching,
    result: matching?.result, error: task.error || matching?.error }
}

const practiceClasses = new Set(['Blunder', 'Mistake', 'Missed Opportunity', 'Missed Brilliance'])

function SaveMistakeControl({ gameId, ply, stockfishReady }: { gameId: number; ply: number; stockfishReady: boolean }) {
  const task = useStudyTask<Awaited<ReturnType<typeof SaveGameMistakeExercise>>>()
  const { preferences: { language } } = usePreferences()
  return <div className="review-moments">
    <div className="coordinate-actions">
      {task.result ? <a className="chess-button primary" href={'#training/' + task.result.id}>{message(language, 'practiceSavedNow')}</a>
        : <button className="chess-button" type="button" disabled={!stockfishReady || task.busy}
          onClick={() => void task.run((id) => SaveGameMistakeExercise(id, gameId, ply - 1))}>{message(language, 'saveForTraining')}</button>}
      {task.busy && <button className="chess-button" type="button" onClick={task.cancel}>{message(language, 'labCancel')}</button>}
    </div>
    {task.busy && <p role="status">{message(language, 'checkingExercise')}</p>}
    {task.error && <p role="alert">{task.error}</p>}
    {task.result && <p role="status">{message(language, 'savedForTraining')}</p>}
  </div>
}

export function GameReviewPanel({ gameId, gameMoves, ply, onJump, perspective, orientation, task, stockfishReady, autoStart = false, showStartButton = true }: {
  gameId: number
  gameMoves: readonly Move[]
  ply: number
  onJump: (ply: number) => void
  perspective: Color
  orientation: Color
  task: ReturnType<typeof useGameReview>
  stockfishReady: boolean
  autoStart?: boolean
  showStartButton?: boolean
}) {
  const [savedProgress, setSavedProgress] = useState<{ done: number; error?: string }>()
  const [continuation, setContinuation] = useState<{ moves: Move[]; title: string }>()
  const { preferences: { language } } = usePreferences()
  const { busy, cancel, progress, start } = task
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
    void SavedGameReviewProgress(gameId, task.fast).then((done) => {
      if (current) setSavedProgress({ done })
    }).catch((cause: unknown) => {
      if (current) setSavedProgress({ done: 0, error: errorMessage(cause) })
    })
    return () => { current = false }
  }, [gameId, stockfishReady, busy, task.fast])

  useEffect(() => {
    if (autoStart && stockfishReady && !task.loadingSaved && !result && savedProgress?.done === 0 && !savedProgress.error && !autoStarted.current) {
      autoStarted.current = true
      start()
    }
  }, [autoStart, stockfishReady, result, task.loadingSaved, savedProgress])

  if (!showStartButton && !busy && !savedProgress?.done && !savedProgress?.error && !task.loadingSaved && stockfishReady && !task.error && !result) return null

  const graph = result?.moves.flatMap((review, index) => review.Played?.Score?.kind
    ? [{ ply: index + 1, x: (index + 1) / result.moves.length * 100, y: 100 - whiteShare(review.Played.Score) }] : [])
  const moments = result ? reviewMoments(result.moves) : []

  return (
    <section className="panel notation-panel" aria-label="Completed game analysis">
      <h2>{message(language, 'labReview')}</h2>
      {showStartButton && <ReviewSpeed task={task} />}
      {busy ? <div className="notation-actions">
        <progress aria-label="Analyzed half-moves" value={progress.total ? progress.done : undefined} max={progress.total || 1} />
        <span role="status">{progress.done} / {progress.total || '…'} half-moves</span>
        <button className="chess-button" type="button" onClick={cancel}>Pause analysis</button>
      </div> : showStartButton && <button className="chess-button" type="button" onClick={start} disabled={!stockfishReady || task.loadingSaved || !savedProgress}>
        {savedProgress?.done ? 'Resume analysis' : result ? 'Reanalyze with Stockfish' : 'Analyze every move'}
      </button>}
      {!busy && Boolean(savedProgress?.done) &&
        <p role="status">Progress saved for {savedProgress?.done} of {gameMoves.length} half-moves.</p>}
      {!busy && savedProgress?.error && <p role="alert">Could not load saved progress. {savedProgress.error}</p>}
      {task.loadingSaved && <p role="status">Loading the saved review…</p>}
      {!stockfishReady && !result && !task.loadingSaved && <p>Set up Stockfish in Settings to run game analysis.</p>}
      {task.error && <p className="chess-message error" role="alert">{task.error}</p>}
      {result && graph && <>
        {result.source && <p className="engine-summary">Saved review · {result.source.engine || 'Stockfish'} · {message(language, result.source.fast ? 'reviewFast' : 'reviewConfigured')}</p>}
        {result.accuracy && <p>Game accuracy · {(['white', 'black'] as const).flatMap((side) => {
          const value = result.accuracy?.[side]
          return value ? [`${side === 'white' ? 'White' : 'Black'} ${value.percent.toFixed(1)}% (${value.moves} moves)`] : []
        }).join(' · ')}</p>}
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
          onJump(Math.min(result.moves.length, Math.max(1, Math.round((event.clientX - bounds.left) / bounds.width * result.moves.length))))
        }}>
          <svg viewBox="0 0 100 100" preserveAspectRatio="none" role="img" aria-label="White advantage above the center line">
            <line x1="0" y1="50" x2="100" y2="50" stroke="currentColor" vectorEffect="non-scaling-stroke" opacity=".35" />
            <polyline points={graph.map(({ x, y }) => x + ',' + y).join(' ')} fill="none" stroke="currentColor"
              strokeWidth="2" vectorEffect="non-scaling-stroke" />
            {graph.map(({ x, y, ply: pointPly }) => <circle key={pointPly} cx={x} cy={y} r={ply === pointPly ? 2 : .65} fill="currentColor" />)}
          </svg>
        </div>
        <ClassificationSummary key={gameId} reviews={result.moves} moves={gameMoves} ply={ply} onJump={onJump} />
        {selected && <div className="review-evidence">
          <MoveExplanationPanel side={orientation} fen={reviewedPosition} review={selected} perspective={perspective} />
          {best && played && <>
          {(bestReplay || playedReplay) && <div className="coordinate-actions">
            {bestReplay && <button className="chess-button" type="button"
              onClick={() => setContinuation({ moves: bestReplay, title: 'Stockfish recommendation' })}>Replay recommended line</button>}
            {playedReplay && <button className="chess-button" type="button"
              onClick={() => setContinuation({ moves: playedReplay, title: 'Stockfish line for the played move' })}>Replay played line</button>}
          </div>}
          <details>
            <summary>Analysis evidence</summary>
            <p>{explainScore(played.Score, perspective)}{selected.LossCP != null ? ' · ' + selected.LossCP + ' cp lost' : ''}</p>
            <p>{depth}</p>
            <p>Best continuation <MoveLine side={orientation} fen={reviewedPosition} line={best.Variation} /></p>
            {played.UCI !== best.UCI && <p>Played continuation <MoveLine side={orientation} fen={reviewedPosition} line={played.Variation} /></p>}
            {selected.Exceptional && <p><MoveToken fen={reviewedPosition} side={orientation}>{selected.Exceptional.SAN}</MoveToken> · Brilliance {selected.Exceptional.Brilliance}/100</p>}
            {selected.DefensiveResource && <p>Stockfish found an exceptional defensive resource.</p>}
          </details>
          </>}
          {selected.Confidence !== 'provisional' && practiceClasses.has(selected.Class) && <SaveMistakeControl key={gameId + ':' + ply} gameId={gameId} ply={ply} stockfishReady={stockfishReady} />}
        </div>}
      </>}
      {continuation && <ContinuationDialog {...continuation} orientation={orientation} onClose={() => setContinuation(undefined)} />}
    </section>
  )
}

export function ReviewSpeed({ task }: { task: ReturnType<typeof useGameReview> }) {
  const { preferences: { language } } = usePreferences()
  return <label className="review-speed">
    <input type="checkbox" checked={task.fast} disabled={task.busy}
      onChange={event => task.chooseFast(event.target.checked)} />
    <span>{message(language, 'reviewFast')}<small>{message(language, 'reviewFastHint')}</small></span>
  </label>
}
