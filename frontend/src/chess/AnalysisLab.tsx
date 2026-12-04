import { useEffect, useMemo, useRef, useState } from 'react'
import { Chess, DEFAULT_POSITION, type Color, type Move, type Square } from 'chess.js'
import {
  ArrowDownUp, Check, ChevronLeft, ChevronRight, ChevronsLeft, ChevronsRight, ClipboardCopy,
  Download, FilePlus, History, RotateCcw, Save, Undo2,
} from 'lucide-react'
import { ExportPGN, GamePGN, RankVerifiedAnalysis, SaveGames, VerifyEngineAnalysis } from '../../wailsjs/go/main/App'
import { ClipboardSetText } from '../../wailsjs/runtime/runtime'
import { usePreferences } from '../preferencesContext'
import { message, type Message } from '../localization'
import type { CoachPosition } from '../CoachWorkspace'
import type { engine } from '../../wailsjs/go/models'
import { Chessboard, PieceImage, type BoardMove } from './Chessboard'
import type { BoardArrow } from './BoardArrows'
import { EnginePanel, EvaluationBar } from './EnginePanel'
import { GameReviewPanel, useGameReview } from './GameReviewPanel'
import { ComparisonPanel } from './ComparisonPanel'
import { candidateColorRank, describeVariation, keepEngineAlternatives, presentArrows } from './enginePresentation'
import { TeachingInstruction } from './TeachingInstruction'
import { classificationLabel, MoveClassification } from './MoveClassification'
import type { intelligence } from '../../wailsjs/go/models'
import { ContinuationDialog } from './ContinuationDialog'
import { type AnalysisEngine, usePositionAnalysis } from './useEngine'
import type { PlayingStyle } from './playingStyle'
import { Dialog, NotationDialog } from './NotationDialog'
import { importMessage, storePGN } from './library'
import {
  errorMessage, exportPGN, gameRecord, importPGN, newStudy, pieceNames, playMove, positionAt,
  positionStatus, promotions, replaySAN, validatePosition, type Promotion, type Study,
} from './study'

const analysisViews = { engine: 'labEngine', moves: 'labMoves', review: 'labReview', compare: 'labCompare' } as const
type AnalysisView = keyof typeof analysisViews

function MoveList({ moves, ply, reviews, onJump, visible }: {
  moves: Move[]; ply: number; reviews?: intelligence.Review[]; onJump: (ply: number) => void; visible: boolean
}) {
  const { preferences: { language } } = usePreferences()
  const t = (key: Message) => message(language, key)
  const active = useRef<HTMLButtonElement>(null)
  const list = useRef<HTMLDivElement>(null)
  const rows = useMemo(() => {
    const numbers = new Map<string, { white?: number; black?: number }>()
    moves.forEach((move, index) => {
      const number = move.before.split(' ')[5]
      const row = numbers.get(number) ?? {}
      if (move.color === 'w') row.white = index + 1
      else row.black = index + 1
      numbers.set(number, row)
    })
    return Array.from(numbers)
  }, [moves])

  useEffect(() => {
    if (!visible || !list.current || !active.current) return
    const container = list.current.getBoundingClientRect()
    const button = active.current.getBoundingClientRect()
    if (button.bottom > container.bottom) list.current.scrollTop += button.bottom - container.bottom + 4
    if (button.top < container.top) list.current.scrollTop += button.top - container.top - 4
  }, [ply, visible])

  function entry(index?: number) {
    if (index === undefined) return <span className="move-blank">…</span>
    const move = moves[index - 1]
    const review = reviews?.[index - 1]
    const classification = review?.Played?.UCI === move.lan ? review?.Class : undefined
    const label = classification && classificationLabel(classification, language)
    return <button className="move-entry" type="button" aria-current={index === ply ? 'step' : undefined}
      aria-label={label ? move.san + ', ' + label : undefined} title={label || undefined}
      ref={index === ply ? active : undefined} onClick={() => onJump(index)}>
      {move.san}{classification && <MoveClassification name={classification} />}
    </button>
  }

  return (
    <section className="panel move-panel" aria-label={t('labHistory')}>
      <header className="move-heading">
        <History size={17} aria-hidden="true" /><h2>{t('labHistory')}</h2>
      </header>
      <div ref={list} className="move-list" aria-label={t('labRecordedMoves')}>
        {rows.length === 0 && <p>{t('labEmptyHistory')}</p>}
        {rows.map(([number, row]) => (
          <div className="move-row" key={number}>
            <span className="move-number">{number}.</span>{entry(row.white)}{entry(row.black)}
          </div>
        ))}
      </div>
    </section>
  )
}

function MoveNavigation({ ply, total, loading, onJump }: { ply: number; total: number; loading: boolean; onJump: (ply: number) => void }) {
  const { preferences: { language } } = usePreferences()
  const controls = [
    { label: 'labFirst', icon: ChevronsLeft, target: 0, atLimit: ply === 0 },
    { label: 'labPrevious', icon: ChevronLeft, target: ply - 1, atLimit: ply === 0 },
    { label: 'labNext', icon: ChevronRight, target: ply + 1, atLimit: ply === total },
    { label: 'labLast', icon: ChevronsRight, target: total, atLimit: ply === total },
  ] as const
  return <div className="analysis-replay">
    <span>{ply ? message(language, 'labMoveCounter', { current: ply, total }) : message(language, 'labStartPosition')}</span>
    <div className="move-navigation" role="group" aria-label={message(language, 'labReplay')}>
      {controls.map(({ label, icon: Icon, target, atLimit }) => <button type="button" key={label} className="chess-icon-button"
        title={message(language, label)} aria-label={message(language, label)} disabled={loading || atLimit} onClick={() => onJump(target)}>
        <Icon size={19} aria-hidden="true" />
      </button>)}
    </div>
  </div>
}

export function AnalysisLab({ active, gameId, gamePly, stockfishReady, engineStatus, engineError, playingStyle, onPlayingStyleChange,
  engineName, engineChoice, engineChoices, onEngineChoice, onCoach }: {
  active: boolean
  gameId?: number
  gamePly: number
  stockfishReady: boolean
  engineStatus?: engine.Status
  engineError: string
  playingStyle: PlayingStyle
  onPlayingStyleChange: (style: PlayingStyle) => void
  engineName: AnalysisEngine
  engineChoice: string
  engineChoices: readonly string[]
  onEngineChoice: (choice: string) => void
  onCoach: (position: CoachPosition) => void
}) {
  const [study, setStudy] = useState(newStudy)
  const [ply, setPly] = useState(0)
  const [orientation, setOrientation] = useState<Color>('w')
  const [selected, setSelected] = useState<Square>()
  const [animation, setAnimation] = useState<BoardMove>()
  const [continuation, setContinuation] = useState<Move[]>()
  useEffect(() => { if (!active) setContinuation(undefined) }, [active])
  const [promotion, setPromotion] = useState<BoardMove>()
  const [dialog, setDialog] = useState<'PGN' | 'FEN' | 'reset'>()
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  const [openedGame, setOpenedGame] = useState<number>()
  const [savedStudy, setSavedStudy] = useState<Study>()
  const reviewTask = useGameReview(active ? gameId : undefined)
  const loading = gameId !== undefined && gameId !== openedGame
  const [busy, setBusy] = useState(false)
  const { preferences, update } = usePreferences()
  const t = (key: Message) => message(preferences.language, key)
  const [panelChoice, setPanelChoice] = useState<{ gameId?: number; panel: AnalysisView }>()
  const [perspective, setPerspective] = useState<Color>('w')
  const [showArrows, setShowArrows] = useState(true)
  const [arrowChoice, setArrowChoice] = useState<{ fen: string; engine: AnalysisEngine; san: string }>()
  const [comparisonArrow, setComparisonArrow] = useState<{ key: string; uci: string }>()
  const fen = positionAt(study, ply)
  const chess = useMemo(() => new Chess(fen), [fen])
  const status = useMemo(() => positionStatus(study, ply, chess), [study, ply, chess])
  const pieces = useMemo(() => new Map(chess.board().flat().flatMap((piece) => piece ? [[piece.square, piece] as const] : [])), [chess])
  const legal = useMemo(() => status.result ? [] : chess.moves({ verbose: true }), [chess, status.result])
  const movable = useMemo(() => new Set(legal.map((move) => move.from)), [legal])
  const savedReview = reviewTask.result?.gameId === gameId && study === savedStudy ? reviewTask.result?.review : undefined
  const playedReview = savedReview?.moves[ply - 1]
  const moveClass = playedReview?.Played?.UCI === study.moves[ply - 1]?.lan ? playedReview?.Class : undefined
  const reviewScore = savedReview?.moves[ply - 1]?.Played?.Score ?? (ply === 0 ? savedReview?.moves[0]?.Best?.Score : undefined)
  const analysis = usePositionAnalysis(fen, legal.length, active && !loading && !reviewTask.busy, engineStatus, engineName)
  const nativeLines = analysis.result?.lines
  const analysisId = analysis.result?.id
  const completed = analysis.result?.state === 'complete'
  const [verification, setVerification] = useState<{ source: engine.Line[]; lines?: engine.Line[]; error?: string }>()
  useEffect(() => {
    if (!completed || engineName === 'Stockfish' || analysisId === undefined || !nativeLines?.length) return
    let current = true
    void VerifyEngineAnalysis(engineName, analysisId, fen, legal.length).then((lines) => {
      if (current) setVerification({ source: nativeLines, lines })
    }).catch((error: unknown) => {
      if (current) setVerification({ source: nativeLines, error: errorMessage(error) })
    })
    return () => { current = false }
  }, [analysisId, completed, engineName, fen, legal.length, nativeLines])
  const checked = verification?.source === nativeLines ? verification : undefined
  const rawLines = engineName === 'Stockfish' ? nativeLines : checked?.lines
  const effectiveStyle = playingStyle === 'Automatic' && engineName === 'Patricia' ? 'Aggressive' : playingStyle
  const [ranking, setRanking] = useState<{ fen: string; style: PlayingStyle; source: engine.Line[]; lines: engine.Line[]; chosen: string }>()
  useEffect(() => {
    if (!completed || !rawLines?.length || effectiveStyle === 'Best') return
    let current = true
    void RankVerifiedAnalysis(fen, effectiveStyle, rawLines).then((result) => {
      if (current) setRanking({ fen, style: effectiveStyle, source: rawLines, lines: result.lines, chosen: result.style })
    }).catch(() => {})
    return () => { current = false }
  }, [completed, fen, effectiveStyle, rawLines])
  const currentRanking = ranking?.fen === fen && ranking.style === effectiveStyle && ranking.source === rawLines ? ranking : undefined
  const displayedLines = useMemo(() =>
    keepEngineAlternatives(rawLines ?? nativeLines ?? [], currentRanking?.lines),
  [rawLines, nativeLines, currentRanking])
  const lines = useMemo(() => {
    const converted = displayedLines?.map((line) => describeVariation(fen, line)) ?? []
    const valid = converted.filter((line) => line !== undefined)
    return valid.length === converted.length ? valid : []
  }, [fen, displayedLines])
  const selectedRank = arrowChoice?.fen === fen && arrowChoice.engine === engineName
    ? lines.find((line) => line.san === arrowChoice.san)?.rank : undefined
  const bestUci = completed ? rawLines?.[0]?.moves[0] : undefined
  const bestRank = lines.find((line) => line.uci === bestUci)?.rank
  const coloredLines = lines.map((line) => ({ ...line, colorRank: candidateColorRank(line.rank, bestRank) }))
  const { arrows, provisional } = presentArrows(coloredLines, showArrows, engineName === 'Stockfish' || Boolean(rawLines),
    preferences.visualTeaching ? undefined : selectedRank)
  const comparisonKey = [gameId, ply, fen, engineName].join('|')
  const comparisonMove = comparisonArrow?.key === comparisonKey && active
    ? legal.find((move) => move.lan === comparisonArrow.uci) : undefined
  const reviewedBest = savedReview?.moves[ply]?.Best
  const reviewedMove = !loading ? legal.find((move) => move.lan === reviewedBest?.UCI) : undefined
  const reviewArrows: BoardArrow[] = reviewedMove && showArrows ? [{ ...reviewedMove, rank: 1 }] : []
  const boardArrows = comparisonMove && showArrows ? [{ ...comparisonMove, rank: 1 }] : arrows.length ? arrows : reviewArrows
  const recommendedLine = lines.find((line) => line.rank === selectedRank) ?? lines.find((line) => line.rank === bestRank)
  const liveTeachingMove = completed && rawLines?.length ? legal.find((move) => move.lan === recommendedLine?.uci) : undefined
  const teachingMove = preferences.visualTeaching && active && !loading && !status.result
    ? comparisonMove ?? liveTeachingMove ?? reviewedMove
    : undefined
  const liveColorRank = completed && rawLines?.length
    ? coloredLines.find((line) => line.uci === teachingMove?.lan)?.colorRank : undefined
  const comparisonIsAlternative = comparisonMove && (bestRank !== undefined || (reviewedMove && comparisonMove.lan !== reviewedMove.lan))
  const teachingColorRank = liveColorRank ?? (comparisonIsAlternative ? 2 : undefined)
  const teachingArrows = completed && rawLines?.length ? arrows : reviewArrows
  const isTeachingBest = Boolean(teachingMove && (teachingMove.lan === bestUci || (!liveTeachingMove && teachingMove === reviewedMove)))
  const showBestArrow = teachingArrows.some((line) => (line.colorRank ?? line.rank) === 1)
  const waitingForTeachingMove = loading || analysis.busy || Boolean(
    completed && engineName !== 'Stockfish' && nativeLines?.length && !checked,
  )
  const choices = selected ? legal.filter((move) => move.from === selected) : []
  const targets = new Set(choices.map((move) => move.to))
  const checkedKing = chess.inCheck()
    ? Array.from(pieces.entries()).find(([, piece]) => piece.type === 'k' && piece.color === chess.turn())?.[0]
    : undefined
  const canSave = Boolean(study.originalPGN || study.moves.length || study.initialFen !== DEFAULT_POSITION)

  function load(next: Study, cursor = 0) {
    setStudy(next)
    setPly(cursor)
    setSelected(undefined)
    setAnimation(undefined)
    setError('')
    setNotice('')
  }

  useEffect(() => {
    if (!gameId) {
      setOpenedGame(undefined)
      return
    }
    let active = true
    GamePGN(gameId).then((pgn) => {
      if (active) {
        const imported = importPGN(pgn)[0]
        load(imported, Math.min(gamePly, imported.moves.length))
        setSavedStudy(imported)
      }
    }).catch((cause: unknown) => {
      if (active) setError(errorMessage(cause))
    }).finally(() => {
      if (active) setOpenedGame(gameId)
    })
    return () => { active = false }
  }, [gameId, gamePly])

  function jump(index: number) {
    setAnimation(index === ply + 1 ? study.moves[index - 1] : undefined)
    setPly(index)
    setSelected(undefined)
    setError('')
  }

  function applyMove(from: Square, to: Square, promoted?: Promotion) {
    try {
      const following = study.moves[ply]
      if (following?.from === from && following.to === to && following.promotion === promoted) {
        jump(ply + 1)
        return
      }
      const next = playMove(study, ply, from, to, promoted)
      setStudy(next)
      setPly(ply + 1)
      setAnimation({ from, to })
      setSelected(undefined)
      setNotice('')
      setError('')
    } catch (cause) {
      setError(errorMessage(cause))
    } finally {
      setPromotion(undefined)
    }
  }

  function attemptMove(from: Square, to: Square) {
    if (loading || status.result || from === to) return
    const options = legal.filter((move) => move.from === from && move.to === to)
    if (options.length === 0) {
      setError('That move is illegal in this position.')
      return
    }
    if (options.some((move) => move.promotion)) setPromotion({ from, to })
    else applyMove(from, to)
  }

  function selectSquare(square: Square) {
    if (loading || status.result) return
    if (selected && targets.has(square)) {
      attemptMove(selected, square)
    } else {
      const piece = pieces.get(square)
      setSelected(selected !== square && piece?.color === chess.turn() ? square : undefined)
      setError('')
    }
  }

  function undo() {
    const moves = study.moves.slice(0, -1)
    load({ ...study, moves, result: '*', originalPGN: undefined }, moves.length)
  }

  async function action(run: () => Promise<string>) {
    setBusy(true)
    setError('')
    setNotice('')
    try {
      setNotice(await run())
    } catch (cause) {
      setError(errorMessage(cause))
    } finally {
      setBusy(false)
    }
  }

  const resultText = { '1-0': 'Recorded result · White won', '0-1': 'Recorded result · Black won', '1/2-1/2': 'Recorded result · Draw', '*': '' }
  const recorded = ply === study.moves.length && !status.result ? resultText[study.result] : ''
  const players = [study.headers.White, study.headers.Black]
  const matchTitle = players.some((player) => player && player !== '?') ? players.map((player) => !player || player === '?' ? 'Unknown' : player).join(' vs ') : ''

  const canReview = active && !loading && Boolean(gameId && study === savedStudy && study.result !== '*' && study.moves.length)
  const canCompare = active && !loading && !reviewTask.busy
  const availableViews: AnalysisView[] = canReview ? ['engine', 'moves', 'review', 'compare'] : ['engine', 'moves', 'compare']
  const requestedView = panelChoice?.gameId === gameId ? panelChoice?.panel : undefined
  const view = requestedView && availableViews.includes(requestedView) && (requestedView !== 'compare' || canCompare)
    ? requestedView : canReview ? 'review' : 'engine'

  return (
    <>
      <div className="analysis-grid analysis-workbench" aria-busy={loading}>
        <div className="analysis-board-column">
          <section className="board-panel analysis-board-stage" aria-label={t('labPosition')}>
            <div className="board-status" role="status">
              <span className={'turn-marker ' + (chess.turn() === 'w' ? 'white-side' : 'black-side')} />
              <strong>{loading ? t('labLoading') : recorded || status.text}</strong>
              {matchTitle && <span className="match-title" title={matchTitle}>{matchTitle}</span>}
            </div>
            <div className={preferences.visualTeaching ? 'board-with-evaluation teaching-board' : 'board-with-evaluation'}>
              <EvaluationBar score={reviewScore ?? rawLines?.[0]?.score} orientation={orientation} perspective={perspective}
                toggle={() => setPerspective(perspective === 'w' ? 'b' : 'w')} />
              <Chessboard pieces={pieces} orientation={orientation} selected={selected} legalTargets={targets}
                movable={loading ? undefined : movable} lastMove={study.moves[ply - 1]} animation={animation} checkedKing={checkedKing}
                classification={preferences.moveClassifications && preferences.boardClassifications ? moveClass : undefined}
                arrows={preferences.visualTeaching ? teachingArrows : boardArrows}
                provisionalArrows={!preferences.visualTeaching && !comparisonMove && arrows.length > 0 && provisional}
                teaching={teachingMove && { from: teachingMove.from, to: teachingMove.to, colorRank: teachingColorRank }}
                showTeachingArrow={showArrows} onSelect={selectSquare} onMove={attemptMove} />
            </div>
            <MoveNavigation ply={ply} total={study.moves.length} loading={loading} onJump={jump} />
            <div className="board-controls">
              <button type="button" className="chess-button" onClick={() => {
                setAnimation(undefined)
                setOrientation(orientation === 'w' ? 'b' : 'w')
              }}><ArrowDownUp size={15} aria-hidden="true" /> {t('flipBoard')}</button>
              <button type="button" className="chess-button" onClick={undo} disabled={loading || !ply || ply !== study.moves.length}>
                <Undo2 size={15} aria-hidden="true" /> {t('labUndo')}
              </button>
              <button type="button" className="chess-button" onClick={() => setDialog('reset')} disabled={loading || !canSave}>
                <RotateCcw size={15} aria-hidden="true" /> {t('labReset')}
              </button>
              <label className="coordinates-toggle">
                <input type="checkbox" checked={preferences.coordinates} onChange={(event) => update({ coordinates: event.target.checked })} />
                {t('boardCoordinates')}
              </label>
            </div>
            <div className="teaching-controls">
              <label className="engine-enable">
                <input type="checkbox" checked={preferences.visualTeaching}
                  onChange={(event) => update({ visualTeaching: event.target.checked })} />
                {t('labTeaching')}
              </label>
              <button type="button" className="chess-button" disabled={loading} onClick={() => onCoach({
                fen, orientation,
                line: lines.find((line) => line.uci === bestUci)?.replay ??
                  (reviewedMove && reviewedBest ? replaySAN(fen, reviewedMove.lan, reviewedBest.Variation) ?? [reviewedMove] : []),
                reviewed: moveClass ? { move: study.moves[ply - 1], classification: moveClass } : undefined,
              })}>{t('labCoach')}</button>
              {!loading && !status.result && !reviewTask.busy && liveTeachingMove && recommendedLine &&
                <button type="button" className="chess-button" onClick={() => setContinuation(recommendedLine.replay)}>
                  {t('labContinuation')}
                </button>}
            </div>
            {preferences.visualTeaching && !status.result && <TeachingInstruction move={teachingMove} waiting={waitingForTeachingMove}
              showBestArrow={showBestArrow} best={isTeachingBest} />}
          </section>
          <details className="panel notation-panel analysis-tools">
            <summary>{t('labTools')}</summary>
            <div className="notation-actions">
              <button className="chess-button" type="button" disabled={busy || loading} onClick={() => setDialog('PGN')}><FilePlus size={16} aria-hidden="true" /> {t('importPGN')}</button>
              <button className="chess-button" type="button" disabled={busy || loading} onClick={() => setDialog('FEN')}><FilePlus size={16} aria-hidden="true" /> {t('labImportFEN')}</button>
              <button className="chess-button" type="button" disabled={busy || loading || !canSave} onClick={() => void action(async () =>
                (await ExportPGN(exportPGN(study))) ? 'PGN exported.' : '',
              )}><Download size={16} aria-hidden="true" /> {t('labExportPGN')}</button>
              <button className="chess-button" type="button" disabled={busy || loading} onClick={() => void action(async () => {
                if (!await ClipboardSetText(positionAt(study, ply))) throw new Error('The FEN could not be copied.')
                return 'FEN copied to clipboard.'
              })}><ClipboardCopy size={16} aria-hidden="true" /> {t('labCopyFEN')}</button>
              <button className="chess-button primary save-game" type="button" disabled={busy || loading || !canSave}
                onClick={() => void action(async () => importMessage(await SaveGames([gameRecord(study)])))}>
                <Save size={16} aria-hidden="true" /> {t('labSave')}
              </button>
            </div>
            {status.claimable && !recorded && ply === study.moves.length && <button type="button" className="chess-button draw-claim"
              onClick={() => {
                setStudy({ ...study, result: '1/2-1/2', originalPGN: undefined })
                setNotice('Draw claimed by ' + status.claimable + '.')
              }} title={'Claim draw by ' + status.claimable}><Check size={16} aria-hidden="true" /> {t('labClaim')}</button>}
          </details>
          {error && <p className="chess-message error" role="alert">{error}</p>}
          {notice && <p className="chess-message success" role="status">{notice}</p>}
        </div>
        <div className="analysis-side analysis-inspector">
          <div className="analysis-views" role="group" aria-label={t('labPanels')}>
            {availableViews.map((item) => <button key={item} className="chess-button" type="button"
              aria-pressed={view === item} disabled={item === 'compare' && !canCompare}
              onClick={() => setPanelChoice({ gameId, panel: item })}>{t(analysisViews[item])}</button>)}
          </div>
          <div hidden={view !== 'moves'}>
            <MoveList moves={study.moves} ply={ply} onJump={jump} visible={view === 'moves'}
              reviews={preferences.moveClassifications && preferences.historyClassifications ? savedReview?.moves : undefined} />
          </div>
          <div hidden={view !== 'engine'}>
            <EnginePanel status={engineStatus} analysis={analysis} lines={coloredLines} perspective={perspective}
              bestRank={bestRank} legalMoves={legal.length}
              prediction={engineName === 'Maia' && nativeLines?.[0] ? describeVariation(fen, nativeLines[0])?.san : undefined}
              engineName={engineName} engineChoice={engineChoice} engineChoices={engineChoices} onEngineChoice={onEngineChoice}
              scoreSource={engineName === 'Stockfish' || rawLines ? 'Stockfish' : engineName}
              verificationMessage={provisional && lines.length > 0
                ? (preferences.visualTeaching ? '' : t('labProvisionalArrows') + ' · ') + t(checked?.error
                  ? 'labVerificationUnavailable'
                  : completed ? 'labVerifying' : 'labPendingVerification')
                : undefined}
              playingStyle={playingStyle} onPlayingStyleChange={onPlayingStyleChange}
              appliedStyle={currentRanking?.chosen ?? (completed && playingStyle === 'Best' ? 'Best' : undefined)}
              selected={selectedRank} onSelect={(rank) => {
                if (!showArrows) setShowArrows(true)
                const line = lines.find((item) => item.rank === rank)
                setArrowChoice(!line || (showArrows && rank === selectedRank) ? undefined : { fen, engine: engineName, san: line.san })
              }}
              arrows={showArrows} onArrows={setShowArrows} ended={Boolean(status.result)} error={engineError} />
          </div>
          <div hidden={view !== 'review'}>
            {canReview && gameId &&
              <GameReviewPanel key={gameId} gameId={gameId} gameMoves={study.moves} ply={ply} onJump={jump} perspective={perspective}
                orientation={orientation} task={reviewTask} stockfishReady={stockfishReady} />}
          </div>
          <div hidden={view !== 'compare'}>
            {canCompare && <ComparisonPanel key={comparisonKey} fen={fen}
              ready={legal.length > 0 || ply > 0} positionBusy={analysis.busy} style={playingStyle} perspective={perspective}
              previous={study.moves[ply - 1]} onArrow={(uci) => setComparisonArrow(uci ? { key: comparisonKey, uci } : undefined)}
              onCoach={(uci) => {
                const move = legal.find((candidate) => candidate.lan === uci)
                if (move) onCoach({ fen, orientation, line: [move], comparisonMove: uci })
              }} />}
          </div>
        </div>
      </div>
      {(dialog === 'PGN' || dialog === 'FEN') && <NotationDialog kind={dialog} onClose={() => setDialog(undefined)} onImport={async (text) => {
        if (dialog === 'FEN') {
          load(newStudy(validatePosition(text)))
          setNotice('Position loaded.')
        } else {
          const imported = await storePGN(text)
          load(imported.study)
          setNotice(importMessage(imported.result))
        }
      }} />}
      {dialog === 'reset' && <Dialog title={t('labResetBoard')} onClose={() => setDialog(undefined)}>
        <p className="dialog-copy">{t('labResetHelp')}</p>
        <div className="dialog-actions">
          <button className="chess-button" type="button" onClick={() => setDialog(undefined)}>{t('labCancel')}</button>
          <button className="chess-button primary" type="button" onClick={() => { load(newStudy()); setDialog(undefined) }}>{t('labResetBoard')}</button>
        </div>
      </Dialog>}
      {promotion && <Dialog title="Choose promotion" onClose={() => setPromotion(undefined)}>
        <div className="promotion-choices">
          {promotions.map((piece) => (
            <button className="chess-button" key={piece} type="button" aria-label={'Promote to ' + pieceNames[piece]}
              onClick={() => applyMove(promotion.from, promotion.to, piece)}>
              <PieceImage piece={{ type: piece, color: chess.turn() }} /><span>{pieceNames[piece]}</span>
            </button>
          ))}
        </div>
      </Dialog>}
      {active && continuation && <ContinuationDialog moves={continuation} orientation={orientation}
        onClose={() => setContinuation(undefined)} />}
    </>
  )
}
