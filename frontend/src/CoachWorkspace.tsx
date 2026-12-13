import { useMemo, useState } from 'react'
import { Chess, DEFAULT_POSITION, type Color, type Move } from 'chess.js'
import { ExplainVerifiedMoveOffline } from '../wailsjs/go/main/App'
import type { coach, intelligence } from '../wailsjs/go/models'
import { MoveBoard } from './chess/MoveBoard'
import { TeachingInstruction } from './chess/TeachingInstruction'
import { message, type Message } from './localization'
import { useStudyTask } from './chess/useStudyTask'
import { usePreferences } from './preferencesContext'
import { classificationLabel } from './chess/MoveClassification'

export type CoachPosition = {
  fen: string
  orientation: Color
  line: Move[]
  comparisonMove?: string
  reviewed?: { move: Move; classification: string; review?: intelligence.Review }
}

const questions = {
  look: 'coachLook',
  move: 'coachMove',
  reply: 'coachReply',
} as const
type Question = keyof typeof questions

export function CoachWorkspace({ position }: { position?: CoachPosition }) {
  const initial: CoachPosition = position ?? { fen: DEFAULT_POSITION, orientation: 'w', line: [] }
  const { preferences } = usePreferences()
  const t = (key: Message) => message(preferences.language, key)
  const [moves, setMoves] = useState<Move[]>([])
  const [question, setQuestion] = useState<Question>('look')
  const explanation = useStudyTask<coach.Explanation>()
  const lastMove = moves.at(-1)
  const fen = lastMove?.after ?? initial.fen
  const reviewed = moves.length === 0 ? initial.reviewed : undefined
  const chess = useMemo(() => new Chess(fen), [fen])
  const [recommendation, reply] = initial.line
  const demonstration = question === 'move' && moves.length === 0 ? recommendation
    : question === 'reply' && moves.length === 1 && lastMove?.lan === recommendation?.lan ? reply
    : undefined

  function answer() {
    if (chess.isCheckmate()) return t('coachMate')
    if (chess.isStalemate()) return t('coachStalemate')
    if (question === 'move') return t('coachNeedsMove')
    if (question === 'reply') {
      if (moves.length === 0 && reply) return t('coachTryReply')
      return t('coachNeedsReply')
    }
    if (chess.inCheck()) return t('coachCheck')
    if (lastMove?.captured) return t('coachCapture')
    return t('coachScan')
  }

  const hint = demonstration ?? (question === 'reply' && moves.length === 0 && reply ? recommendation : undefined)
  return (
    <div className="analysis-grid">
      <section className="board-panel" aria-label={t('coachBoard')}>
        <div className="board-status"><strong>{t(chess.turn() === 'w' ? 'coachWhiteToMove' : 'coachBlackToMove')}</strong></div>
        <MoveBoard key={fen} fen={fen} orientation={initial.orientation} enabled={!chess.isCheckmate() && !chess.isStalemate()}
          lastMove={lastMove ?? reviewed?.move} classificationReview={reviewed?.review}
          classification={preferences.moveClassifications && preferences.boardClassifications ? reviewed?.classification : undefined}
          teaching={hint} onMove={(move) => setMoves([...moves, move])} />
        <div className="board-controls">
          <button type="button" className="chess-button" disabled={!moves.length} onClick={() => setMoves([])}>{t('coachReset')}</button>
          <a className="chess-button" href="#analysis">{t('analysis')}</a>
        </div>
      </section>
      <section className="panel engine-panel" aria-label={t('coachOffline')}>
        <h2>{t('coachOffline')}</h2>
        {reviewed && <p className="engine-summary">{classificationLabel(reviewed.classification, preferences.language, reviewed.review)}</p>}
        <div className="engine-actions" aria-label={t('coachQuestions')}>
          {Object.entries(questions).map(([id, label]) =>
            <button key={id} type="button" className="chess-button" aria-pressed={question === id}
              onClick={() => setQuestion(id as Question)}>{t(label)}</button>)}
        </div>
        {demonstration ? <TeachingInstruction move={demonstration} waiting={false} />
          : <p className="engine-summary" role="status">{answer()}</p>}
        {initial.comparisonMove && !moves.length && <details>
          <summary>{t('coachEvidence')}</summary>
          <button type="button" className="chess-button" disabled={explanation.busy} onClick={() => {
            const move = initial.comparisonMove
            if (move) void explanation.run((id) => ExplainVerifiedMoveOffline(id, initial.fen, move, 'Plan'))
          }}>{t('coachExplainPlan')}</button>
          {explanation.busy && <button type="button" className="chess-button" onClick={explanation.cancel}>{t('labCancel')}</button>}
          {explanation.error && <p role="alert">{explanation.error}</p>}
          {explanation.result && <ul>{explanation.result.facts.map((fact) => <li key={fact}>{fact}</li>)}</ul>}
        </details>}
      </section>
    </div>
  )
}
