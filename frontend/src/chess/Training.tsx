import { useEffect, useMemo, useRef, useState } from 'react'
import { Chess, type Square } from 'chess.js'
import { CancelStudyTask, GenerateTrainingExercise, ListGames, NextTrainingReview, PlayerProfile, ReplayTrainingReply, SubmitTrainingMove, TrainingPlan, TrainingStats } from '../../wailsjs/go/main/App'
import type { intelligence, storage } from '../../wailsjs/go/models'
import { message as translate } from '../localization'
import { MoveBoard } from './MoveBoard'
import { Chessboard } from './Chessboard'
import { errorMessage, pieceNames } from './study'
import { useStudyTask } from './useStudyTask'
import { playerSide } from './playerSide'
import { firstTrainingHint } from './trainingHint'
import { trainingContinuation } from './parseTrainingLine'
import { TrainingContinuation } from './TrainingContinuation'
import { MoveClassification, classificationLabel, classificationName } from './MoveClassification'
import { usePreferences } from '../preferencesContext'

function ExerciseBoard({ exercise, onAttempt }: { exercise: intelligence.TrainingExercise; onAttempt: () => void }) {
  const { preferences } = usePreferences()
  const [history, setHistory] = useState<string[]>()
  const [pendingReplay, setPendingReplay] = useState<string[]>()
  const chess = useMemo(() => {
    const position = new Chess(exercise.fen)
    for (const move of history ?? []) position.move(move)
    return position
  }, [exercise.fen, history])
  const orientation = useMemo(() => new Chess(exercise.fen).turn(), [exercise.fen])
  const legal = useMemo(() => chess.moves({ verbose: true }), [chess])
  const pieces = useMemo(() => new Map(chess.board().flat().flatMap((piece) => piece ? [[piece.square, piece] as const] : [])), [chess])
  const [selected, setSelected] = useState<Square>()
  const [promotion, setPromotion] = useState<{ from: Square; to: Square }>()
  const [answer, setAnswer] = useState('')
  const [message, setMessage] = useState('')
  const [revealed, setRevealed] = useState(false)
  const [busy, setBusy] = useState(false)
  const [hint, setHint] = useState(0)
  const [failed, setFailed] = useState(false)
  const [practicingLine, setPracticingLine] = useState(false)
  const continuation = useMemo(() => trainingContinuation(exercise.fen, exercise.solution, exercise.line ?? []), [exercise])
  const active = useRef<string | undefined>(undefined)
  useEffect(() => () => {
    if (active.current) void CancelStudyTask(active.current).catch(() => {})
    active.current = undefined
  }, [])
  const locked = busy || Boolean(pendingReplay) || (revealed && !history) || chess.isGameOver()
  const targets = new Set(locked ? [] : legal.filter((move) => move.from === selected).map((move) => move.to))

  async function run(operation: (task: string) => Promise<() => void>) {
    if (active.current) return
    const task = crypto.randomUUID()
    active.current = task
    setBusy(true)
    try {
      const apply = await operation(task)
      if (active.current === task) apply()
    } catch (error) {
      if (active.current === task) setMessage(errorMessage(error))
    } finally {
      if (active.current === task) {
        active.current = undefined
        setBusy(false)
      }
    }
  }

  function reply(moves: string[]) {
    setPendingReplay(moves)
    void run(async (task) => {
      const response = await ReplayTrainingReply(task, exercise.id, moves)
      return () => {
        setHistory(response ? [...moves, response] : moves)
        setPendingReplay(undefined)
        setMessage(response ? 'Stockfish replied.' : 'Replay complete.')
      }
    })
  }

  function submit(uci: string) {
    setSelected(undefined)
    if (history) {
      reply([...history, uci])
      return
    }
    setAnswer(uci)
    void run(async (task) => {
      const correct = await SubmitTrainingMove(task, exercise.id, uci, hint > 0 || failed)
      return () => {
        onAttempt()
        setMessage(!uci ? 'Solution revealed. This exercise will return for review.' : correct
          ? uci === exercise.solution ? 'Correct.' : 'Stockfish verified this alternative.'
          : 'Try another move.')
        if (correct || !uci) setRevealed(true)
        else setFailed(true)
      }
    })
  }

  function choose(from: Square, to: Square) {
    if (locked) return
    const choices = legal.filter((move) => move.from === from && move.to === to)
    if (!choices.length) return
    if (choices[0].promotion) setPromotion({ from, to })
    else void submit(choices[0].lan)
  }

  const solution = history ? undefined : legal.find((move) => move.lan === exercise.solution)
  const reviewedMove = revealed && !history
    ? legal.find(move => move.san === exercise.played || move.lan === exercise.played) : undefined
  const hintText = !revealed && hint && solution
    ? hint === 1 ? firstTrainingHint(exercise.fen, exercise.played, solution)
      : hint === 2 ? 'Look for a move with your ' + pieceNames[solution.piece] + '.'
        : 'Start from the highlighted square, ' + solution.from + '.'
    : undefined
  if (practicingLine && continuation) {
    return <TrainingContinuation moves={continuation} onBack={() => setPracticingLine(false)} />
  }
  return (
    <div className="training-board-wrap">
      <p>{history ? 'Offline replay against Stockfish' : (chess.turn() === 'w' ? 'White' : 'Black') + ' to move · Find the improvement at ply ' + (exercise.ply + 1)}</p>
      <Chessboard pieces={pieces} orientation={orientation} selected={selected} legalTargets={targets}
        movable={new Set(locked ? [] : legal.map((move) => move.from))}
        arrows={revealed && solution ? [{ from: solution.from, to: solution.to, rank: 1 }] : []}
        onSelect={(square) => {
          if (locked) return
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
        {!revealed && <>
          <button type="button" className="chess-button" disabled={busy || hint === 3 || !solution} onClick={() => {
            setHint(hint + 1)
            setSelected(hint === 2 ? solution?.from : undefined)
            setPromotion(undefined)
          }}>{hint ? 'Next hint' : 'Show hint'}</button>
          <button type="button" className="chess-button" disabled={busy} onClick={() => submit('')}>Reveal solution</button>
        </>}
        {revealed && <button type="button" className="chess-button" disabled={busy} onClick={() => {
          setHistory(history ? undefined : [])
          setPendingReplay(undefined)
          setPromotion(undefined)
          setSelected(undefined)
          setMessage('')
        }}>{history ? 'Back to solution' : 'Replay against Stockfish'}</button>}
        {revealed && !history && continuation && <button type="button" className="chess-button"
          onClick={() => setPracticingLine(true)}>Practice the continuation</button>}
        {pendingReplay && !busy && <button type="button" className="chess-button" onClick={() => reply(pendingReplay)}>Retry Stockfish reply</button>}
        {busy && <button type="button" className="chess-button" onClick={() => {
          if (active.current) void CancelStudyTask(active.current).catch(() => {})
          active.current = undefined
          setBusy(false)
        }}>Cancel</button>}
      </div>
      {hintText && <p role="status">{hintText}</p>}
      {busy && <p role="status">Checking with Stockfish or saving your review…</p>}
      {message && <p role="status">{!history && answer ? legal.find((move) => move.lan === answer)?.san + ' · ' : ''}{message}</p>}
      {revealed && !history && <>
        {reviewedMove && preferences.moveClassifications && preferences.boardClassifications &&
          <details><summary>{translate(preferences.language, 'reviewLastMove')}</summary>
            <MoveBoard fen={reviewedMove.after} orientation={orientation} enabled={false}
              lastMove={reviewedMove} classification={exercise.class} onMove={() => {}} />
          </details>}
        <p><strong>{exercise.san}</strong> · Played {exercise.played} ·{' '}
          <span title={classificationLabel(exercise.class, preferences.language)}>{classificationName(exercise.class, preferences.language)}
            {preferences.moveClassifications && <MoveClassification name={exercise.class} />}
          </span>
        </p>
        {exercise.line?.length > 0 && <details><summary>Show saved line</summary><p>{exercise.line.join(' ')}</p></details>}
        {exercise.evidence?.map((note) => <p key={note}>{note}</p>)}
      </>}
      {history && <p>{chess.history().join(' ')}</p>}
    </div>
  )
}

function TrainingSearch({ game, side, style, onAttempt }: { game: number; side: string; style: string; onAttempt: () => void }) {
  const task = useStudyTask<intelligence.TrainingExercise | null>()
  return <>
    <div className="engine-actions">
      <button type="button" className="chess-button primary" disabled={task.busy || !game || !side}
        onClick={() => void task.run((id) => GenerateTrainingExercise(id, game, side, style))}>Find exercise</button>
      {task.busy && <button type="button" className="chess-button" onClick={task.cancel}>Cancel</button>}
    </div>
    {task.busy && <p role="status">Checking up to eight moves for this side…</p>}
    {task.error && <p role="alert">{task.error}</p>}
    {task.result === null && <p>No verified exercise was found in this search.</p>}
    {task.result && <ExerciseBoard key={task.result.id} exercise={task.result} onAttempt={onAttempt} />}
  </>
}

export function Training({ defaultStyle = 'Best', chessComPlayer, daily }: { defaultStyle?: string; chessComPlayer: string; daily: boolean }) {
  const [games, setGames] = useState<storage.GamePage>()
  const [offset, setOffset] = useState(0)
  const [game, setGame] = useState(0)
  const [override, setOverride] = useState('')
  const [profile, setProfile] = useState<intelligence.PlayerProfile | null>()
  const [style, setStyle] = useState(defaultStyle)
  const [error, setError] = useState('')
  const [stats, setStats] = useState<storage.TrainingStats>()
  const [attempt, setAttempt] = useState(0)
  const [plan, setPlan] = useState<storage.TrainingPlan>()
  const review = useStudyTask<intelligence.TrainingExercise | null>()
  const reviewed = () => setAttempt((count) => count + 1)
  const selectedGame = games?.games.find((item) => item.id === game)
  const player = profile === undefined ? '' : profile?.player.trim() || chessComPlayer.trim()
  const objective = profile?.weaknesses.find((item) => item.priority === 1 && item.games >= 2)
  const objectiveExample = objective?.examples.at(0)
  const detected = playerSide(selectedGame, player)
  const side = override || detected

  useEffect(() => {
    let current = true
    void PlayerProfile().then((profile) => {
      if (current) setProfile(profile ?? null)
    }).catch(() => {
      if (current) setProfile(null)
    })
    return () => { current = false }
  }, [])

  useEffect(() => {
    let current = true
    ListGames('', 'completed', offset).then((page) => {
      if (current) {
        setGames(page)
        setGame(page.games[0]?.id ?? 0)
        setOverride('')
      }
    }).catch((cause: unknown) => { if (current) setError(errorMessage(cause)) })
    return () => { current = false }
  }, [offset])

  useEffect(() => {
    let current = true
    function refresh() {
      void Promise.all([TrainingStats(), TrainingPlan()]).then(([value, trainingPlan]) => {
        if (current) { setStats(value); setPlan(trainingPlan) }
      }).catch((cause: unknown) => {
        if (current) setError(errorMessage(cause))
      })
    }
    refresh()
    const timer = window.setInterval(refresh, 30_000)
    return () => { current = false; window.clearInterval(timer) }
  }, [attempt])

  const focus = plan?.skills.find((skill) => skill.due > 0)
  return <div className="training-layout">
    <section className="panel engine-panel" aria-label="Scheduled practice">
      <h2>{daily ? 'Daily plan' : 'Scheduled reviews'}</h2>
      {daily && objective && <section className="review-moments" aria-label="Weekly learning objective">
        <h3>Weekly learning objective · {objective.label}</h3>
        <p>{objective.practice}</p>
        <p className="engine-summary">Seen in {objective.games} games in your saved Player Profile.</p>
        {objectiveExample && <div><a className="chess-button"
          href={'#analysis/' + objectiveExample.gameId + '/' + objectiveExample.ply}>Practice an example from your games</a></div>}
      </section>}
      {plan && <>
        {daily && <div className="training-goals">
          <label><span>Today <strong>{plan.today} / 3</strong></span><progress value={Math.min(plan.today, 3)} max={3} /></label>
          <label><span>This week <strong>{plan.week} / 12</strong></span><progress value={Math.min(plan.week, 12)} max={12} /></label>
        </div>}
        {daily && Boolean(plan.skills.length) && <ul className="skill-list">
          {plan.skills.map((skill) => <li key={skill.style}><strong>{skill.style}</strong>
            <span>{skill.due} ready · {skill.mastered} of {skill.total} mastered</span></li>)}
        </ul>}
        {daily && plan.skills.length > 0 && <p>Mastery requires four unassisted scheduled solutions in a row.</p>}
        <div className="engine-actions"><button type="button" className="chess-button primary" disabled={!focus || review.busy}
          onClick={() => void review.run(() => NextTrainingReview(focus?.style ?? ''))}>
          {focus ? 'Review ' + focus.style : 'No reviews ready'}
        </button></div>
      </>}
      {review.error && <p role="alert">{review.error}</p>}
      {review.result === null && <p>No reviews ready.</p>}
      {review.result && <ExerciseBoard key={review.result.id} exercise={review.result} onAttempt={reviewed} />}
    </section>
    <section className="panel engine-panel" aria-label="Completed game training">
      <h2>Train from your games</h2>
      <div className="engine-form">
        <label>Completed game
          <select value={game} onChange={(event) => { setGame(Number(event.target.value)); setOverride('') }}>
            {games?.games.map((item) => <option key={item.id} value={item.id}>{item.white} vs {item.black} · {item.playedOn}</option>)}
          </select>
        </label>
        <div className="engine-actions">
          <button type="button" className="chess-button" disabled={offset === 0} onClick={() => setOffset(offset - 40)}>Previous games</button>
          <button type="button" className="chess-button" disabled={!games?.hasMore} onClick={() => setOffset(offset + 40)}>Next games</button>
        </div>
        <div className="engine-fields">
          <label>Your side<select value={side} disabled={!selectedGame} onChange={(event) => setOverride(event.target.value)}>
            <option value="">{detected ? 'Use detected side' : 'Select a side'}</option>
            <option value="w">White{selectedGame ? ' · ' + selectedGame.white : ''}</option>
            <option value="b">Black{selectedGame ? ' · ' + selectedGame.black : ''}</option>
          </select></label>
          <label>Training style<select value={style} onChange={(event) => setStyle(event.target.value)}>
            {['Best', 'Aggressive', 'Defensive', 'Tactical', 'Brilliant', 'Opening', 'Endgame'].map((name) => <option key={name}>{name}</option>)}
          </select></label>
        </div>
        {selectedGame && <p className="engine-summary">{detected
          ? player + ' played ' + (detected === 'w' ? 'White' : 'Black') + '.'
          : 'Choose your name next to White or Black.'}</p>}
      </div>
      {error && <p className="engine-summary" role="alert">{error}</p>}
      {games && !games.games.length && <p className="engine-summary">Import a completed PGN in My Games to begin.</p>}
      {stats && <p className="engine-summary">{stats.correct} correct · {stats.attempts} attempts</p>}
      <TrainingSearch key={game + '|' + side + '|' + style} game={game} side={side} style={style} onAttempt={reviewed} />
    </section>
  </div>
}
