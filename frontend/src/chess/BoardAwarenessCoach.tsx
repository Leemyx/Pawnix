import { useMemo, useState } from 'react'
import { Chess, DEFAULT_POSITION, type Color, type Move } from 'chess.js'
import { BoardAwarenessContinuation } from '../../wailsjs/go/main/App'
import { message, type Message } from '../localization'
import { awarenessLevels } from '../preferences'
import { usePreferences } from '../preferencesContext'
import { awarenessRegion, inspectAwareness, replayAwarenessLine, type AwarenessObservation } from './boardAwareness'
import { ContinuationDialog } from './ContinuationDialog'
import { MoveBoard } from './MoveBoard'
import { boardPieceNames } from './pieceLabels'
import { newStudy, positionStatus } from './study'
import { useStudyTask } from './useStudyTask'
import './boardAwareness.css'

export type AwarenessPosition = { fen: string; orientation: Color }

const prompts = {
  'king-safety': ['awarenessCheck', 'awarenessCheckWhy'],
  'hanging-piece': ['awarenessDanger', 'awarenessHangingWhy'],
  'immediate-danger': ['awarenessDanger', 'awarenessDangerWhy'],
  'tactical-opportunity': ['awarenessCapture', 'awarenessCaptureWhy'],
  'undefended-piece': ['awarenessLoose', 'awarenessLooseWhy'],
} as const satisfies Record<AwarenessObservation['category'], readonly [Message, Message]>

const regions = {
  top: { left: 'awarenessTopLeft', right: 'awarenessTopRight' },
  bottom: { left: 'awarenessBottomLeft', right: 'awarenessBottomRight' },
} as const

export function BoardAwarenessCoach({ source }: { source?: AwarenessPosition }) {
  const [moves, setMoves] = useState<Move[]>([])
  const [orientation, setOrientation] = useState<Color>(source?.orientation ?? 'w')
  const initial = source?.fen ?? DEFAULT_POSITION
  const fen = moves.at(-1)?.after ?? initial

  return <PracticePosition key={fen + ':' + moves.length} fen={fen} orientation={orientation}
    initial={initial} moves={moves}
    onMove={(move) => setMoves((current) => [...current, move])}
    onUndo={() => setMoves((current) => current.slice(0, -1))}
    onReset={() => setMoves([])} onFlip={() => setOrientation((current) => current === 'w' ? 'b' : 'w')} />
}

function PracticePosition({ fen, initial, moves, orientation, onMove, onUndo, onReset, onFlip }: {
  fen: string
  initial: string
  moves: Move[]
  orientation: Color
  onMove: (move: Move) => void
  onUndo: () => void
  onReset: () => void
  onFlip: () => void
}) {
  const { preferences: { language, awarenessMaximum: maximum, awarenessHighlight: highlight }, update } = usePreferences()
  const t = (key: Message) => message(language, key)
  const [revealed, setRevealed] = useState(1)
  const [dismissed, setDismissed] = useState(false)
  const solution = useStudyTask<string[]>()
  const level = Math.min(revealed, maximum, 4)
  const { position, observation, ended } = useMemo(() => {
    const position = new Chess(fen)
    const ended = !!positionStatus({ ...newStudy(initial), moves }, moves.length, position).result
    return { position, ended, observation: ended ? undefined : inspectAwareness(position)[0] }
  }, [fen, initial, moves])
  const focus = observation?.focus
  const region = focus && awarenessRegion(focus.square, orientation)
  const prompt = observation && prompts[observation.category]
  const line = useMemo(() => solution.result ? replayAwarenessLine(fen, solution.result) : [], [fen, solution.result])
  const closeSolution = () => setDismissed(true)

  return <div className="analysis-grid">
    <section className="board-panel" aria-label={t('coachBoard')}>
      <div className="board-status"><strong>{t(ended ? 'awarenessEnded'
        : position.turn() === 'w' ? 'coachWhiteToMove' : 'coachBlackToMove')}</strong></div>
      <MoveBoard fen={fen} orientation={orientation} enabled={!ended} lastMove={moves.at(-1)}
        awarenessFocus={highlight && level >= 3 ? focus?.square : undefined} onMove={onMove} />
      <div className="board-controls">
        <button type="button" className="chess-button" onClick={onFlip}>{t('flipBoard')}</button>
        <button type="button" className="chess-button" onClick={onUndo} disabled={!moves.length}>{t('awarenessUndo')}</button>
        <button type="button" className="chess-button" onClick={onReset} disabled={!moves.length}>{t('coachReset')}</button>
      </div>
    </section>
    <section className="panel engine-panel">
      <h2>{t('awarenessTitle')}</h2>
      <div role="status">
        {prompt && focus && region ? <>
          <p className="engine-summary">{message(language, 'awarenessLevel', { level })}</p>
          <p>{t(prompt[0])}</p>
          {level >= 2 && <p>{t(regions[region.vertical][region.horizontal])}</p>}
          {level >= 3 && <p>{message(language, 'awarenessPiece', { piece: t(boardPieceNames[focus.color][focus.type]), square: focus.square })}</p>}
          {level >= 4 && <p>{t(prompt[1])}</p>}
        </> : <p>{t('awarenessNone')}</p>}
      </div>
      <div className="engine-actions">
        {prompt && <button type="button" className="chess-button" disabled={level >= Math.min(maximum, 4)}
          onClick={() => setRevealed(level + 1)}>{t('awarenessNext')}</button>}
        {!ended && maximum === 5 && (solution.busy
          ? <button type="button" className="chess-button" onClick={solution.cancel}>{t('awarenessCancel')}</button>
          : <button type="button" className="chess-button" onClick={() => {
            setDismissed(false)
            if (!line.length) void solution.run((id) => BoardAwarenessContinuation(id, fen))
          }}>{t('awarenessSolution')}</button>)}
      </div>
      {solution.busy && <p role="status">{t('awarenessThinking')}</p>}
      {solution.error && <p role="alert">{solution.error}</p>}
      {solution.result && !line.length && <p role="alert">{t('awarenessInvalidLine')}</p>}
      <p className="engine-summary">{message(language, 'awarenessTurns', { count: moves.length })}</p>
      <details className="awareness-settings">
        <summary>{t('awarenessConfig')}</summary>
        <label>{t('awarenessMaximum')}
          <select className="chess-input" value={maximum} onChange={(event) => {
            const next = awarenessLevels.find((value) => String(value) === event.target.value)
            if (!next) return
            if (next < 5) {
              solution.cancel()
              closeSolution()
            }
            setRevealed(Math.min(revealed, next))
            update({ awarenessMaximum: next })
          }}>
            {awarenessLevels.map((value) => <option key={value} value={value}>{value}</option>)}
          </select>
        </label>
        <label className="engine-enable">
          <input type="checkbox" checked={highlight} onChange={(event) => update({ awarenessHighlight: event.target.checked })} />
          {t('awarenessHighlight')}
        </label>
      </details>
      <div className="engine-actions">
        <a className="chess-button" href="#analysis">{t('analysis')}</a>
        <a className="chess-button" href="#replay">{t('replay')}</a>
      </div>
    </section>
    {maximum === 5 && line.length > 0 && !dismissed &&
      <ContinuationDialog moves={line} orientation={orientation} title={t('awarenessSolution')} onClose={closeSolution} />}
  </div>
}
