import { MoveFeedbackToast } from './MoveClassification'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Chess, DEFAULT_POSITION, type Color, type Move } from 'chess.js'
import { message } from '../localization'
import type { intelligence } from '../../wailsjs/go/models'
import { MoveList } from './MoveList'
import { CancelStudyTask, OfflineMove, ReviewStudyMoveWithHistory, SaveGames } from '../../wailsjs/go/main/App'
import { GameReviewPanel, useGameReview } from './GameReviewPanel'
import { MoveBoard } from './MoveBoard'
import { adaptiveLevel, applyOfflineMove, createOfflineMatch, finishOfflineMatch, flagOfflineMatch, pauseOfflineMatch, remaining, type OfflineMatch } from './offlineMatch'
import { errorMessage, gameRecord, positionAt, positionStatus, type Study } from './study'
import { useStudyTask } from './useStudyTask'
import { usePreferences } from '../preferencesContext'
import { resolvePremove, type Premove } from './premove'

function clockText(ms: number) {
  const total = Math.ceil(ms / 1000)
  return Math.floor(total / 60) + ':' + String(total % 60).padStart(2, '0')
}

function flag(match: OfflineMatch, now: number) {
  if (!match.baseMs || match.startedAt === null || remaining(match, match.turn, now) > 0) return match
  const position = new Chess(positionAt(match.study, match.study.moves.length))
  const material = position.board().flat().some((piece) => piece && piece.color !== match.turn && piece.type !== 'k')
  return flagOfflineMatch(match, now, material)
}

function MatchClocks({ match, active, onTimeout }: {
  match: OfflineMatch; active: boolean; onTimeout: (match: OfflineMatch, stamp: number) => void
}) {
  const ongoing = match.study.result === '*'
  const [, tick] = useState(0)
  useEffect(() => {
    if (!active || !ongoing) return
    const timer = window.setInterval(() => {
      const stamp = performance.now()
      const left = remaining(match, match.turn, stamp)
      if (left <= 0) onTimeout(match, stamp)
      else tick(Math.ceil(left / 1000))
    }, 200)
    return () => window.clearInterval(timer)
  }, [active, ongoing, match, onTimeout])
  const now = performance.now()
  return <div className="match-clocks">
    {(['w', 'b'] as const).map((side) => <div key={side} className={ongoing && match.turn === side ? 'active-clock' : ''}>
      <span>{side === 'w' ? 'White' : 'Black'}</span><strong>{clockText(remaining(match, side, now))}</strong>
    </div>)}
  </div>
}

export function PlayOffline({ active, ready, player }: { active: boolean; ready: boolean; player: string }) {
  const { preferences } = usePreferences()
  const [color, setColor] = useState<Color>('w')
  const [level, setLevel] = useState(3)
  const [minutes, setMinutes] = useState(0)
  const [increment, setIncrement] = useState(0)
  const [training, setTraining] = useState(false)
  const [adaptive, setAdaptive] = useState(false)
  const [adaptiveTier, setAdaptiveTier] = useState(() => {
    const value = Number(localStorage.getItem('chess-nexus.offline-difficulty'))
    return Number.isInteger(value) && value >= 1 && value <= 5 ? value : 3
  })
  const [match, setMatch] = useState<OfflineMatch>()
  const [cursor, setCursor] = useState<number>()
  const [saved, setSaved] = useState<{ match: string; game: number }>()
  const [saveError, setSaveError] = useState('')
  const [saveRetry, setSaveRetry] = useState(0)
  const [engineError, setEngineError] = useState('')
  const [hintRequested, setHintRequested] = useState(false)
  const [resume, setResume] = useState(0)
  const [confirmReset, setConfirmReset] = useState(false)
  const [queued, setQueued] = useState<Premove>()
  const [premoveMessage, setPremoveMessage] = useState('')
  const adjusted = useRef('')
  const task = useStudyTask<{ fen: string; match: string; move: string; hint: boolean }>()
  const currentGame = match && saved?.match === match.id ? saved.game : undefined
  const review = useGameReview(active ? currentGame : undefined)
  const ply = match?.study.moves.length ?? 0
  const shown = cursor ?? ply
  const fen = match ? positionAt(match.study, ply) : ''
  const ongoing = match?.study.result === '*'
  const botTurn = ongoing && match.turn !== match.color
  const botEligible = active && ready && botTurn && match?.startedAt !== null

  const [grades, setGrades] = useState<Record<number, intelligence.Review>>({})
  const [gradeStatus, setGradeStatus] = useState<{ match: string; ply: number; failed: boolean }>()
  const liveEnabled = preferences.liveClassifications && preferences.moveClassifications &&
    (preferences.boardClassifications || preferences.historyClassifications)
  const liveWindow = active && ready && ongoing && !botTurn && liveEnabled && !hintRequested
  useEffect(() => {
    if (!liveWindow || !match || !ply) return
    let current = true
    let id = ''
    async function classify(game: OfflineMatch) {
      // Review the visible reply first, then the player's preceding move while the engine is idle.
      for (const index of [ply - 1, ply - 2]) {
        const played = game.study.moves[index]
        if (!played || grades[index] || !current) continue
        id = crypto.randomUUID()
        setGradeStatus({ match: game.id, ply: index + 1, failed: false })
        try {
          const result = await ReviewStudyMoveWithHistory(id, played.before, played.lan, game.study.initialFen, game.study.moves.slice(0, index).map((move) => move.lan))
          if (!current) return
          if (result.Played?.UCI !== played.lan || !result.Class) throw new Error()
          setGrades(previous => ({ ...previous, [index]: result }))
        } catch {
          if (current) setGradeStatus({ match: game.id, ply: index + 1, failed: true })
          return
        }
      }
      if (current) setGradeStatus(undefined)
    }
    const timer = window.setTimeout(() => { void classify(match) }, 150)
    return () => {
      current = false
      window.clearTimeout(timer)
      if (id) void CancelStudyTask(id).catch(() => {})
    }
  }, [liveWindow, match?.id, ply])

  function start(source?: Study) {
    task.cancel()
    review.cancel()
    setGrades({})
    setGradeStatus(undefined)
    setCursor(undefined)
    setEngineError('')
    setSaveError('')
    setConfirmReset(false)
    setHintRequested(false)
    setQueued(undefined)
    setPremoveMessage('')
    const stamp = performance.now()
    const date = new Date()
    const pgnDate = [date.getFullYear(), date.getMonth() + 1, date.getDate()].map((n) => String(n).padStart(2, '0')).join('.')
    const baseMs = minutes * 60_000
    const incrementMs = baseMs ? increment * 1000 : 0
    const name = player.trim().slice(0, 100) || 'You'
    setMatch(createOfflineMatch({ id: crypto.randomUUID(), color, training, adaptive: adaptive && !source,
      level: adaptive ? adaptiveTier : level, baseMs, incrementMs },
      { White: color === 'w' ? name : 'Stockfish', Black: color === 'b' ? name : 'Stockfish',
        Event: source ? 'Offline position replay' : 'Offline vs Stockfish', Site: 'Pawnix',
        Date: pgnDate, TimeControl: baseMs ? baseMs / 1000 + '+' + incrementMs / 1000 : '-' }, stamp, source))
  }

  useEffect(() => {
    const stamp = performance.now()
    setMatch((current) => {
      if (!current || current.study.result !== '*') return current
      if (active && current.startedAt === null) return { ...current, startedAt: stamp }
      if (!active && current.startedAt !== null) {
        const timed = flag(current, stamp)
        return pauseOfflineMatch(timed, stamp)
      }
      return current
    })
    if (!active) { task.cancel(); review.cancel(); setQueued(undefined); setPremoveMessage('') }
  }, [active])

  useEffect(() => {
    if (!preferences.premove || !ongoing) setQueued(undefined)
  }, [preferences.premove, ongoing])

  const onTimeout = useCallback((game: OfflineMatch, stamp: number) => {
    setMatch(current => current === game ? flag(current, stamp) : current)
  }, [])

  function request(hint: boolean) {
    if (!match) return
    setHintRequested(hint)
    setEngineError('')
    void task.run(async (id) => ({ fen, match: match.id, hint, move: await OfflineMove(id, fen, hint ? 5 : match.level) }))
  }

  useEffect(() => {
    if (botEligible) request(false)
  }, [botEligible, match?.id, fen, resume])

  const validReply = task.result?.match === match?.id && task.result?.fen === fen ? task.result : undefined

  function move(played: Move, premove?: Move) {
    const stamp = performance.now()
    setMatch((current) => {
      if (!current || current.id !== match?.id || current.study.moves.length !== ply) return current
      const timed = flag(current, stamp)
      if (timed !== current) return timed
      const after = applyOfflineMove(current, played, stamp)
      return premove && after !== current ? applyOfflineMove(after, premove, stamp) : after
    })
  }

  useEffect(() => {
    if (!active || !botTurn || !validReply || validReply.hint) return
    try {
      const reply = new Chess(fen).move(validReply.move)
      const premove = preferences.premove && queued && match ? resolvePremove(reply.after, match.color, queued) : undefined
      if (queued) {
        setQueued(undefined)
        setPremoveMessage(premove ? '' : 'Premove discarded. Choose a legal move.')
      }
      move(reply, premove)
    }
    catch (cause) { setEngineError(errorMessage(cause)) }
  }, [active, botTurn, validReply])

  useEffect(() => {
    if (!match || ongoing) return
    task.cancel()
    if (match.adaptive && adjusted.current !== match.id) {
      adjusted.current = match.id
      const next = adaptiveLevel(match.level, match.study.result, match.color)
      setAdaptiveTier(next)
      localStorage.setItem('chess-nexus.offline-difficulty', String(next))
    }
    if (!match.study.moves.length) return
    let current = true
    setSaveError('')
    void SaveGames([gameRecord(match.study)]).then((result) => {
      if (current) setSaved({ match: match.id, game: result.firstId })
    }).catch((cause: unknown) => {
      if (current) setSaveError(errorMessage(cause))
    })
    return () => { current = false }
  }, [match?.id, ongoing, saveRetry])

  function endMatch(result: '1-0' | '0-1' | '1/2-1/2', reason: string) {
    const stamp = performance.now()
    setMatch((current) => {
      if (current?.id !== match?.id || current?.study.result !== '*') return current
      const timed = flag(current, stamp)
      return timed === current ? finishOfflineMatch(current, result, reason) : timed
    })
  }

  const study = match?.study
  const status = useMemo(() => study ? positionStatus(study, ply) : undefined, [study, ply])
  const shownStatus = useMemo(() => study && shown !== ply ? positionStatus(study, shown) : status,
    [study, shown, ply, status])
  const hint = !botTurn && hintRequested && validReply?.hint ? validReply.move : undefined
  const displayFen = match ? positionAt(match.study, shown) : ''
  const awaitingSave = match && !ongoing && ply > 0 && !currentGame && !saveError
  const playable = active && ongoing && !botTurn && shown === ply && match?.startedAt !== null
  const canQueue = preferences.premove && active && botTurn && shown === ply && match?.startedAt !== null
  const reviewedHint = !ongoing && currentGame && review.result?.gameId === currentGame
    ? review.result.review.moves[shown]?.Best?.UCI : undefined
  const shownMove = match?.study.moves[shown - 1]
  const reviewedMove = !ongoing && currentGame && review.result?.gameId === currentGame
    ? review.result.review.moves[shown - 1] : undefined
  const shownReview = reviewedMove ?? (!ongoing || liveEnabled ? grades[shown - 1] : undefined)
  const classification = shownMove && shownReview?.Played?.UCI === shownMove.lan ? shownReview.Class : undefined
  const boardHint = playable ? hint : reviewedHint

  return <div className="settings-stack play-layout">
    {!match && <section className="panel engine-panel offline-board match-preview" aria-label={message(preferences.language, 'boardThemePreview')}>
      <MoveBoard fen={DEFAULT_POSITION} orientation={color} enabled={false} onMove={() => {}} />
    </section>}
    <section className="panel engine-panel match-settings">
      <h2>{message(preferences.language, 'matchMatchSettings')}</h2>
      <div className="engine-form">
        <div className="engine-fields">
          <label>{message(preferences.language, 'matchPlayAs')}<select value={color} onChange={(event) => setColor(event.target.value as Color)}><option value="w">{message(preferences.language, 'openingWhite')}</option><option value="b">{message(preferences.language, 'openingBlack')}</option></select></label>
          <label>{message(preferences.language, 'matchDifficulty')}<select value={level} disabled={adaptive} onChange={(event) => setLevel(Number(event.target.value))}>
            {[1, 2, 3, 4, 5].map((value) => <option key={value}>{value}</option>)}
          </select></label>
          <label>{message(preferences.language, 'matchTimePer')}<select value={minutes} onChange={(event) => setMinutes(Number(event.target.value))}>
            <option value={0}>{message(preferences.language, 'matchUntimed')}</option>{[1, 3, 5, 10, 15, 30].map((value) => <option key={value} value={value}>{value} min</option>)}
          </select></label>
          <label>{message(preferences.language, 'matchIncrement')}<select disabled={!minutes} value={increment} onChange={(event) => setIncrement(Number(event.target.value))}>
            {[0, 2, 3, 5, 10].map((value) => <option key={value} value={value}>{value} sec</option>)}
          </select></label>
        </div>
        <label><input type="checkbox" checked={adaptive} onChange={(event) => setAdaptive(event.target.checked)} /> {message(preferences.language, 'matchAdaptiveOpponent')}{adaptive ? ' · Next difficulty ' + adaptiveTier : ''}</label>
        <label><input type="checkbox" checked={training} onChange={(event) => setTraining(event.target.checked)} /> {message(preferences.language, 'matchTrainingMode')}</label>
        <div className="engine-actions">
          <button className="chess-button primary" disabled={!ready || Boolean(awaitingSave)} onClick={() => ongoing ? setConfirmReset(true) : start()}>{message(preferences.language, 'matchNewGame')}</button>
          {confirmReset && ongoing && <>
            <button className="chess-button" onClick={() => start()}>Discard current game and restart</button>
            <button className="chess-button" onClick={() => setConfirmReset(false)}>Keep playing</button>
          </>}
        </div>
      </div>
      {!ready && <p>Stockfish is unavailable. Check the engine in Settings.</p>}
    </section>
    {match && <section className="panel engine-panel training-board-wrap offline-board">
      <h2>{match.reason ?? (botTurn ? 'Stockfish to move' : 'Your turn')}</h2>
      {match.baseMs > 0 && <MatchClocks match={match} active={active} onTimeout={onTimeout} />}
      <MoveBoard key={match.id + '|' + shown} fen={displayFen} orientation={match.color}
        enabled={Boolean(playable)} lastMove={shownMove} classificationReview={shownReview} provisionalGrade={!reviewedMove}
        classification={preferences.moveClassifications && preferences.boardClassifications ? classification : undefined}
        premoveColor={canQueue ? match.color : undefined} queuedMove={canQueue ? queued : undefined}
        onPremove={(next) => { setPremoveMessage(''); setQueued(next) }}
        hint={boardHint ? { from: boardHint.slice(0, 2) as Move['from'], to: boardHint.slice(2, 4) as Move['to'] } : undefined}
        onMove={(answer) => { task.cancel(); setHintRequested(false); setPremoveMessage(''); move(answer) }} />
      {liveEnabled && ongoing && <div className="move-feedback-slot">
        {shown === ply && shownReview && <MoveFeedbackToast review={shownReview} />}
      </div>}
      <div className="engine-actions">
        {ongoing && <>
          <button className="chess-button" onClick={() => endMatch(match.color === 'w' ? '0-1' : '1-0', 'You resigned')}>Resign</button>
          {canQueue && queued && <button className="chess-button" onClick={() => setQueued(undefined)}>Cancel premove</button>}
          {playable && match.training && <button className="chess-button" disabled={!ready || task.busy} onClick={() => request(true)}>Show hint</button>}
          {playable && status?.claimable && <button className="chess-button"
            onClick={() => endMatch('1/2-1/2', 'Draw claimed · ' + status.claimable)}>Claim draw</button>}
          {botTurn && !task.busy && (task.error || engineError) && <button className="chess-button" disabled={!ready} onClick={() => setResume((n) => n + 1)}>Retry Stockfish move</button>}
        </>}
        {!ongoing && <>
          <label>Position <select value={shown} onChange={(event) => setCursor(Number(event.target.value))}>
            <option value={0}>Start</option>{match.study.moves.map((played, index) => <option value={index + 1} key={index}>{index + 1}. {played.san}</option>)}
          </select></label>
          <button className="chess-button" disabled={!ready || Boolean(awaitingSave) || Boolean(shownStatus?.result)}
            onClick={() => start({ ...match.study, moves: match.study.moves.slice(0, shown) })}>Play from this position</button>
          {currentGame && <a className="chess-button" href={'#analysis/' + currentGame + '/' + shown}>Open in Analysis Lab</a>}
          {saveError && <button className="chess-button" onClick={() => setSaveRetry((n) => n + 1)}>Retry save</button>}
        </>}
      </div>
      {liveWindow && gradeStatus?.match === match.id && gradeStatus.ply === shown && !classification &&
        <p role="status">{message(preferences.language, gradeStatus.failed ? 'gradeUnavailable' : 'gradePending')}</p>}
      {task.busy && ongoing && <p role="status">{botTurn ? 'Stockfish is thinking…' : 'Checking a hint…'}</p>}
      {ongoing && (canQueue || premoveMessage) && <p role="status">{queued && canQueue
        ? 'Premove queued · ' + queued.from + '–' + queued.to + (queued.promotion ? '=' + queued.promotion.toUpperCase() : '')
        : canQueue ? 'You can queue your next move.' : premoveMessage}</p>}
      {(saveError || ongoing && (task.error || engineError)) && <p role="alert">{saveError || task.error || engineError}</p>}
      {awaitingSave && <p role="status">Saving completed game…</p>}
    </section>}
    {match && (!ongoing || liveEnabled) && <MoveList side={match.color} moves={match.study.moves} ply={shown} visible={active} provisional={!currentGame || !review.result}
      onJump={next => setCursor(next === ply ? undefined : next)}
      reviews={preferences.moveClassifications && preferences.historyClassifications
        ? match.study.moves.map((_, index) => review.result?.gameId === currentGame && currentGame
          ? review.result?.review.moves[index] ?? grades[index] : grades[index]) : undefined} />}
    {active && currentGame && match && ply > 0 && <GameReviewPanel key={currentGame} gameId={currentGame} gameMoves={match.study.moves} ply={shown}
      onJump={setCursor} perspective={match.color} orientation={match.color} task={review} stockfishReady={ready} autoStart />}
  </div>
}
