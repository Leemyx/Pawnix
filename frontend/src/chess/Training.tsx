import { MoveToken, MoveLine } from './MovePreview'
import { useEffect, useMemo, useRef, useState } from 'react'
import { Chess, type Square } from 'chess.js'
import { CancelStudyTask, GenerateTrainingExercise, ListGames, LoadTrainingExercise, NextTrainingReview, PlayerProfile, ReplayTrainingReply, SubmitTrainingMove, TrainingPlan, TrainingStats } from '../../wailsjs/go/main/App'
import type { intelligence, storage } from '../../wailsjs/go/models'
import { message as translate, type Message } from '../localization'
import { MoveBoard } from './MoveBoard'
import { Chessboard } from './Chessboard'
import { errorMessage } from './study'
import { boardPieceNames, promotionNames } from './pieceLabels'
import { useStudyTask } from './useStudyTask'
import { playerSide } from './playerSide'
import { firstTrainingHint, retryCue } from './trainingHint'
import { trainingContinuation } from './parseTrainingLine'
import { TrainingContinuation } from './TrainingContinuation'
import { TeachingInstruction } from './TeachingInstruction'
import { MoveClassification, classificationLabel, classificationName } from './MoveClassification'
import { usePreferences } from '../preferencesContext'

export function SavedExercise({ id }: { id: number }) {
  const { preferences: { language } } = usePreferences()
  const [exercise, setExercise] = useState<intelligence.TrainingExercise | null>()
  const [failed, setFailed] = useState(false)
  useEffect(() => {
    let current = true
    void LoadTrainingExercise(id).then(item => {
      if (!current) return
      if (item) {
        const position = new Chess(item.fen)
        if (item.id !== id || !position.moves({ verbose: true }).some(move => move.lan === item.solution)) {
          setFailed(true)
          return
        }
      }
      setExercise(item ?? null)
    }).catch(() => { if (current) setFailed(true) })
    return () => { current = false }
  }, [id])
  return <div className="training-layout">
    <section className="panel engine-panel">
      {failed ? <p role="alert">{translate(language, 'exerciseLoadError')}</p>
        : exercise ? <ExerciseBoard exercise={exercise} />
          : <p role="status">{translate(language, exercise === null ? 'exerciseMissing' : 'exerciseLoading')}</p>}
      <div className="engine-actions"><a className="chess-button" href="#training">{translate(language, 'backToPlan')}</a></div>
    </section>
  </div>
}

function ExerciseBoard({ exercise, onAttempt }: { exercise: intelligence.TrainingExercise; onAttempt?: () => void }) {
  const { preferences } = usePreferences()
  const t = (key: Message, params?: Record<string, string>) => translate(preferences.language, key, params)
  const [history, setHistory] = useState<string[]>()
  const [pendingReplay, setPendingReplay] = useState<string[]>()
  const chess = useMemo(() => {
    const position = new Chess(exercise.fen)
    for (const move of pendingReplay ?? history ?? []) position.move(move)
    return position
  }, [exercise.fen, history, pendingReplay])
  const stage = useRef<HTMLDivElement>(null)
  const orientation = useMemo(() => new Chess(exercise.fen).turn(), [exercise.fen])
  const legal = useMemo(() => chess.moves({ verbose: true }), [chess])
  const pieces = useMemo(() => new Map(chess.board().flat().flatMap((piece) => piece ? [[piece.square, piece] as const] : [])), [chess])
  const [selected, setSelected] = useState<Square>()
  const [promotion, setPromotion] = useState<{ from: Square; to: Square }>()
  const [answer, setAnswer] = useState('')
  const [notice, setNotice] = useState<Message>()
  const [error, setError] = useState('')
  const [revealed, setRevealed] = useState(false)
  const [busy, setBusy] = useState(false)
  const [hint, setHint] = useState(0)
  const [failed, setFailed] = useState(false)
  const [practicingLine, setPracticingLine] = useState(false)
  useEffect(() => {
    const node = stage.current
    if (!node) return
    node.focus({ preventScroll: true })
    node.scrollIntoView({ block: 'start' })
  }, [exercise.id, practicingLine])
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
    setError('')
    setNotice(undefined)
    setBusy(true)
    try {
      const apply = await operation(task)
      if (active.current === task) apply()
    } catch (error) {
      if (active.current === task) setError(errorMessage(error))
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
        setNotice(response ? 'drillReplied' : 'drillComplete')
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
        onAttempt?.()
        setNotice(!uci ? 'drillRevealed' : correct
          ? uci === exercise.solution ? 'drillSuccess' : 'drillAlternative'
          : retryCue(legal.find(move => move.lan === uci)))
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
    else {
      setPromotion(undefined)
      submit(choices[0].lan)
    }
  }

  const solution = history ? undefined : legal.find((move) => move.lan === exercise.solution)
  const reviewedMove = revealed && !history
    ? legal.find(move => move.san === exercise.played || move.lan === exercise.played) : undefined
  const hintText = !revealed && hint && solution
    ? hint === 1 ? firstTrainingHint(exercise.fen, exercise.played, solution, preferences.language)
      : hint === 2 && solution.promotion && notice === 'drillStalemate' ? t('drillPromotion')
      : hint === 2 ? t('drillPiece', { piece: t(boardPieceNames[solution.color][solution.piece]) })
        : t('drillSquare', { square: solution.from })
    : undefined
  if (practicingLine && continuation) {
    return <div ref={stage} className="training-stage" tabIndex={-1}>
      <TrainingContinuation moves={continuation} onBack={() => setPracticingLine(false)} />
    </div>
  }
  return (
    <div className="training-board-wrap training-stage" ref={stage} tabIndex={-1}>
      <p className="drill-turn">{history ? t('drillReplay') : t(chess.turn() === 'w' ? 'coachWhiteToMove' : 'coachBlackToMove') + ' · ' + t('drillGoal')}</p>
      <div className="drill-workspace">
        <Chessboard pieces={pieces} orientation={orientation} selected={selected} legalTargets={targets}
          checkedKing={chess.isCheck() ? [...pieces].find(([, piece]) => piece.type === 'k' && piece.color === chess.turn())?.[0] : undefined}
          lastMove={history ? chess.history({ verbose: true }).at(-1) : undefined}
          movable={new Set(locked ? [] : legal.map((move) => move.from))}
          teaching={revealed && solution ? { from: solution.from, to: solution.to } : undefined}
          onSelect={(square) => {
            if (locked) return
            if (selected && targets.has(square)) choose(selected, square)
            else { setPromotion(undefined); setSelected(square) }
          }}
          onMove={choose} />
        <div className="drill-feedback">
          {notice && <p role="status" className="drill-notice">{!history && answer ? legal.find((move) => move.lan === answer)?.san + ' · ' : ''}{t(notice)}</p>}
          {revealed && solution && preferences.visualTeaching && <TeachingInstruction move={solution} waiting={false} />}
          {promotion && <div className="engine-actions" aria-label={t('choosePromotion')}>
            {legal.filter((move) => move.from === promotion.from && move.to === promotion.to).map((move) => (
              <button type="button" key={move.lan} className="chess-button" onClick={() => {
                setPromotion(undefined)
                void submit(move.lan)
              }}>{move.promotion && move.promotion in promotionNames ? t(promotionNames[move.promotion as keyof typeof promotionNames]) : move.san}</button>
            ))}
          </div>}
          <div className="engine-actions">
            {!revealed && <>
              <button type="button" className="chess-button" disabled={busy || hint === 3 || !solution} onClick={() => {
                setHint(hint + 1)
                setSelected(hint === 2 ? solution?.from : undefined)
                setPromotion(undefined)
              }}>{t(hint ? 'drillNext' : 'drillHint')}</button>
              <button type="button" className="chess-button" disabled={busy} onClick={() => { setPromotion(undefined); submit('') }}>{t('drillReveal')}</button>
            </>}
            {revealed && <button type="button" className="chess-button" disabled={busy} onClick={() => {
              setHistory(history ? undefined : [])
              setPendingReplay(undefined)
              setPromotion(undefined)
              setSelected(undefined)
              setError('')
              setNotice(undefined)
            }}>{t(history ? 'drillBack' : 'drillReplay')}</button>}
            {revealed && !history && continuation && <button type="button" className="chess-button"
              onClick={() => setPracticingLine(true)}>{t('drillPractice')}</button>}
            {pendingReplay && !busy && <button type="button" className="chess-button" onClick={() => reply(pendingReplay)}>{t('drillReply')}</button>}
            {busy && <button type="button" className="chess-button" onClick={() => {
              if (active.current) void CancelStudyTask(active.current).catch(() => {})
              active.current = undefined
              setBusy(false)
            }}>{t('labCancel')}</button>}
          </div>
          {hintText && <p role="status">{hintText}</p>}
          {busy && <p role="status">{t(history ? 'drillWaitingReply' : 'drillChecking')}</p>}
          {error && <p role="alert">{error}</p>}
          {revealed && !history && <>
            {reviewedMove && preferences.moveClassifications && preferences.boardClassifications &&
              <details><summary>{translate(preferences.language, 'reviewLastMove')}</summary>
                <MoveBoard fen={reviewedMove.after} orientation={orientation} enabled={false}
                  lastMove={reviewedMove} classification={exercise.class} onMove={() => {}} />
              </details>}
            {answer && <p>{t(hint || failed ? 'drillAssisted' : 'drillIndependent')}</p>}
            <p>{t('drillSaved')} <strong><MoveToken fen={exercise.fen}>{exercise.san}</MoveToken></strong> · {t('drillPlayed')} <MoveToken fen={exercise.fen}>{exercise.played}</MoveToken> ·{' '}
              <span title={classificationLabel(exercise.class, preferences.language)}>{classificationName(exercise.class, preferences.language)}
                {preferences.moveClassifications && <MoveClassification name={exercise.class} />}
              </span>
            </p>
            {exercise.line?.length > 0 && <details><summary>{t('drillLine')}</summary><p><MoveLine fen={exercise.fen} line={exercise.line} /></p></details>}
            {exercise.evidence?.map((note) => <p key={note}>{note}</p>)}
          </>}
          {history && <p><MoveLine side={orientation} moves={chess.history({ verbose: true })} /></p>}
        </div>
      </div>
    </div>
  )
}

function TrainingSearch({ game, side, style, onAttempt }: { game: number; side: string; style: string; onAttempt: () => void }) {
  const { preferences: { language } } = usePreferences()
  const task = useStudyTask<intelligence.TrainingExercise | null>()
  return <>
    <div className="engine-actions">
      <button type="button" className="chess-button primary" disabled={task.busy || !game || !side}
        onClick={() => void task.run((id) => GenerateTrainingExercise(id, game, side, style))}>{translate(language, 'drillFind')}</button>
      {task.busy && <button type="button" className="chess-button" onClick={task.cancel}>{translate(language, 'labCancel')}</button>}
    </div>
    {task.busy && <p role="status">{translate(language, 'drillSearching')}</p>}
    {task.error && <p role="alert">{task.error}</p>}
    {task.result === null && <p>{translate(language, 'drillEmpty')}</p>}
    {task.result && <ExerciseBoard key={task.result.id} exercise={task.result} onAttempt={onAttempt} />}
  </>
}

export function Training({ chessComPlayer }: { chessComPlayer: string }) {
  const { preferences: { language } } = usePreferences()
  const t = (key: Message, params?: Record<string, string | number>) => translate(language, key, params)
  const styles: Record<string, Message> = {
    Best: 'drillBest', Aggressive: 'drillAggressive', Defensive: 'drillDefensive', Tactical: 'drillTactical',
    Brilliant: 'drillBrilliant', Opening: 'drillOpening', Endgame: 'drillEndgame',
  }
  const styleName = (id: string) => Object.hasOwn(styles, id) ? t(styles[id]) : id
  const [games, setGames] = useState<storage.GamePage>()
  const [offset, setOffset] = useState(0)
  const [game, setGame] = useState(0)
  const [override, setOverride] = useState('')
  const [profile, setProfile] = useState<intelligence.PlayerProfile | null>()
  const [style, setStyle] = useState('Tactical')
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
    <section className="panel engine-panel" aria-label={t('drillSchedule')}>
      <h2>{t('drillDay')}</h2>
      {objective && <section className="review-moments" aria-label={t('drillObjective')}>
        <h3>{t('drillObjective')} · {objective.label}</h3>
        <p>{objective.practice}</p>
        <p className="engine-summary">{t('drillSeen', { count: objective.games })}</p>
        {objectiveExample && <div><a className="chess-button"
          href={'#analysis/' + objectiveExample.gameId + '/' + objectiveExample.ply}>{t('drillExample')}</a></div>}
      </section>}
      {plan && <>
        <div className="training-goals">
          <label><span>{t('drillToday')} <strong>{plan.today} / 3</strong></span><progress value={Math.min(plan.today, 3)} max={3} /></label>
          <label><span>{t('drillWeek')} <strong>{plan.week} / 12</strong></span><progress value={Math.min(plan.week, 12)} max={12} /></label>
        </div>
        {Boolean(plan.skills.length) && <ul className="skill-list">
          {plan.skills.map((skill) => <li key={skill.style}><strong>{styleName(skill.style)}</strong>
            <span>{t('drillProgress', { due: skill.due, mastered: skill.mastered, total: skill.total })}</span></li>)}
        </ul>}
        {plan.skills.length > 0 && <p>{t('drillMastery')}</p>}
        <div className="engine-actions"><button type="button" className="chess-button primary" disabled={!focus || review.busy}
          onClick={() => void review.run(() => NextTrainingReview(focus?.style ?? ''))}>
          {focus ? t('drillReview', { style: styleName(focus.style) }) : t('drillRest')}
        </button></div>
      </>}
      {review.error && <p role="alert">{review.error}</p>}
      {review.result === null && <p>{t('drillRest')}</p>}
      {review.result && <ExerciseBoard key={review.result.id} exercise={review.result} onAttempt={reviewed} />}
    </section>
    <section className="panel engine-panel" aria-label={t('drillFromGames')}>
      <h2>{t('drillFromGames')}</h2>
      <div className="engine-form">
        <label>{t('drillGame')}
          <select value={game} onChange={(event) => { setGame(Number(event.target.value)); setOverride('') }}>
            {games?.games.map((item) => <option key={item.id} value={item.id}>{item.white} vs {item.black} · {item.playedOn}</option>)}
          </select>
        </label>
        <div className="engine-actions">
          <button type="button" className="chess-button" disabled={offset === 0} onClick={() => setOffset(offset - 40)}>{t('drillPrev')}</button>
          <button type="button" className="chess-button" disabled={!games?.hasMore} onClick={() => setOffset(offset + 40)}>{t('drillMore')}</button>
        </div>
        <div className="engine-fields">
          <label>{t('drillSide')}<select value={side} disabled={!selectedGame} onChange={(event) => setOverride(event.target.value)}>
            <option value="">{t(detected ? 'drillDetected' : 'drillSelect')}</option>
            <option value="w">{t('openingWhite')}{selectedGame ? ' · ' + selectedGame.white : ''}</option>
            <option value="b">{t('openingBlack')}{selectedGame ? ' · ' + selectedGame.black : ''}</option>
          </select></label>
          <label>{t('drillStyle')}<select value={style} onChange={(event) => setStyle(event.target.value)}>
            {Object.keys(styles).map(name => <option key={name} value={name}>{styleName(name)}</option>)}
          </select></label>
        </div>
        {selectedGame && <p className="engine-summary">{detected
          ? player + ' · ' + t(detected === 'w' ? 'openingWhite' : 'openingBlack')
          : t('drillChoose')}</p>}
      </div>
      {error && <p className="engine-summary" role="alert">{error}</p>}
      {games && !games.games.length && <p className="engine-summary">{t('drillImport')}</p>}
      {stats && <p className="engine-summary">{t('drillStats', { correct: stats.correct, attempts: stats.attempts })}</p>}
      <TrainingSearch key={game + '|' + side + '|' + style} game={game} side={side} style={style} onAttempt={reviewed} />
    </section>
  </div>
}
