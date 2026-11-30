import { useEffect, useMemo, useState } from 'react'
import { Chess, type Square } from 'chess.js'
import { GenerateTrainingExercise, ListGames, SubmitTrainingMove, TrainingStats } from '../../wailsjs/go/main/App'
import type { intelligence, storage } from '../../wailsjs/go/models'
import { Chessboard } from './Chessboard'
import { errorMessage } from './study'
import { useStudyTask } from './useStudyTask'

function ExerciseBoard({ exercise, onAttempt }: { exercise: intelligence.TrainingExercise; onAttempt: () => void }) {
  const chess = useMemo(() => new Chess(exercise.fen), [exercise.fen])
  const legal = useMemo(() => chess.moves({ verbose: true }), [chess])
  const pieces = useMemo(() => new Map(chess.board().flat().flatMap((piece) => piece ? [[piece.square, piece] as const] : [])), [chess])
  const [selected, setSelected] = useState<Square>()
  const [promotion, setPromotion] = useState<{ from: Square; to: Square }>()
  const [answer, setAnswer] = useState('')
  const [message, setMessage] = useState('')
  const [revealed, setRevealed] = useState(false)
  const [busy, setBusy] = useState(false)
  const targets = new Set(legal.filter((move) => move.from === selected).map((move) => move.to))

  async function submit(uci: string) {
    setBusy(true)
    setAnswer(uci)
    try {
      const correct = await SubmitTrainingMove(exercise.id, uci)
      onAttempt()
      setMessage(correct ? 'Correct.' : 'Try another move.')
      if (correct) setRevealed(true)
    } catch (error) {
      setMessage(errorMessage(error))
    } finally {
      setBusy(false)
    }
  }

  function choose(from: Square, to: Square) {
    if (busy || revealed) return
    const choices = legal.filter((move) => move.from === from && move.to === to)
    if (!choices.length) return
    if (choices[0].promotion) setPromotion({ from, to })
    else void submit(choices[0].lan)
  }

  const solution = legal.find((move) => move.lan === exercise.solution)
  return (
    <div className="training-board-wrap">
      <p>{chess.turn() === 'w' ? 'White' : 'Black'} to move · Find the improvement at ply {exercise.ply + 1}</p>
      <Chessboard pieces={pieces} orientation={chess.turn()} selected={selected} legalTargets={targets}
        movable={new Set(legal.map((move) => move.from))}
        arrows={revealed && solution ? [{ from: solution.from, to: solution.to, rank: 1 }] : []}
        onSelect={(square) => {
          if (selected && targets.has(square)) choose(selected, square)
          else setSelected(square)
        }}
        onMove={choose} />
      {promotion && <div className="engine-actions" aria-label="Choose promotion">
        {legal.filter((move) => move.from === promotion.from && move.to === promotion.to).map((move) => (
          <button type="button" key={move.lan} className="chess-button" onClick={() => {
            setPromotion(undefined)
            void submit(move.lan)
          }}>{move.san}</button>
        ))}
      </div>}
      <div className="engine-actions">
        <button type="button" className="chess-button" disabled={busy || revealed} onClick={() => setRevealed(true)}>Reveal solution</button>
      </div>
      {message && <p role="status">{answer ? legal.find((move) => move.lan === answer)?.san + ' · ' : ''}{message}</p>}
      {revealed && <p><strong>{exercise.san}</strong> · Played {exercise.played} · {exercise.class}<br />{exercise.line.join(' ')}</p>}
    </div>
  )
}

function TrainingSearch({ game, side, style, onAttempt }: { game: number; side: string; style: string; onAttempt: () => void }) {
  const task = useStudyTask<intelligence.TrainingExercise | null>()
  return <>
    <div className="engine-actions">
      <button type="button" className="chess-button primary" disabled={task.busy || !game}
        onClick={() => void task.run((id) => GenerateTrainingExercise(id, game, side, style))}>Find exercise</button>
      {task.busy && <button type="button" className="chess-button" onClick={task.cancel}>Cancel</button>}
    </div>
    {task.busy && <p role="status">Checking up to eight moves for this side…</p>}
    {task.error && <p role="alert">{task.error}</p>}
    {task.result === null && <p>No verified exercise was found in this search.</p>}
    {task.result && <ExerciseBoard key={task.result.id} exercise={task.result} onAttempt={onAttempt} />}
  </>
}

export function Training({ defaultStyle = 'Best' }: { defaultStyle?: string }) {
  const [games, setGames] = useState<storage.GamePage>()
  const [offset, setOffset] = useState(0)
  const [game, setGame] = useState(0)
  const [side, setSide] = useState('w')
  const [style, setStyle] = useState(defaultStyle)
  const [error, setError] = useState('')
  const [stats, setStats] = useState<storage.TrainingStats>()
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    let current = true
    ListGames('', 'completed', offset).then((page) => {
      if (current) {
        setGames(page)
        setGame(page.games[0]?.id ?? 0)
      }
    }).catch((cause: unknown) => { if (current) setError(errorMessage(cause)) })
    return () => { current = false }
  }, [offset])

  useEffect(() => {
    let current = true
    TrainingStats().then((value) => { if (current) setStats(value) }).catch((cause: unknown) => {
      if (current) setError(errorMessage(cause))
    })
    return () => { current = false }
  }, [attempt])

  return (
    <section className="panel engine-panel" aria-label="Completed game training">
      <h2>Train from your games</h2>
      <div className="engine-form">
        <label>Completed game
          <select value={game} onChange={(event) => setGame(Number(event.target.value))}>
            {games?.games.map((item) => <option key={item.id} value={item.id}>{item.white} vs {item.black} · {item.playedOn}</option>)}
          </select>
        </label>
        <div className="engine-actions">
          <button type="button" className="chess-button" disabled={offset === 0} onClick={() => setOffset(offset - 40)}>Previous games</button>
          <button type="button" className="chess-button" disabled={!games?.hasMore} onClick={() => setOffset(offset + 40)}>Next games</button>
        </div>
        <div className="engine-fields">
          <label>Your side<select value={side} onChange={(event) => setSide(event.target.value)}>
            <option value="w">White</option><option value="b">Black</option>
          </select></label>
          <label>Training style<select value={style} onChange={(event) => setStyle(event.target.value)}>
            {['Best', 'Aggressive', 'Defensive', 'Tactical', 'Brilliant'].map((name) => <option key={name}>{name}</option>)}
          </select></label>
        </div>
      </div>
      {error && <p className="engine-summary" role="alert">{error}</p>}
      {games && !games.games.length && <p className="engine-summary">Import a completed PGN in My Games to begin.</p>}
      {stats && <p className="engine-summary">{stats.correct} correct · {stats.attempts} attempts</p>}
      <TrainingSearch key={game + '|' + side + '|' + style} game={game} side={side} style={style} onAttempt={() => setAttempt((count) => count + 1)} />
    </section>
  )
}
