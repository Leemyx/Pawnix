import { useState } from 'react'
import { Chess, DEFAULT_POSITION, type Color, type Move } from 'chess.js'
import { ExplainVerifiedMoveOffline } from '../wailsjs/go/main/App'
import type { coach } from '../wailsjs/go/models'
import { MoveBoard } from './chess/MoveBoard'
import { TeachingInstruction } from './chess/TeachingInstruction'
import { colorName, pieceNames } from './chess/study'
import { useStudyTask } from './chess/useStudyTask'
import { usePreferences } from './preferencesContext'
import { classificationLabel } from './chess/MoveClassification'

export type CoachPosition = {
  fen: string
  orientation: Color
  line: Move[]
  comparisonMove?: string
  reviewed?: { move: Move; classification: string }
}

const questions = {
  look: 'What should I look for?',
  move: 'Which move can I try?',
  reply: 'How might the opponent reply?',
} as const
type Question = keyof typeof questions

export function CoachWorkspace({ position }: { position?: CoachPosition }) {
  const initial: CoachPosition = position ?? { fen: DEFAULT_POSITION, orientation: 'w', line: [] }
  const { preferences } = usePreferences()
  const [moves, setMoves] = useState<Move[]>([])
  const [question, setQuestion] = useState<Question>('look')
  const explanation = useStudyTask<coach.Explanation>()
  const lastMove = moves.at(-1)
  const fen = lastMove?.after ?? initial.fen
  const reviewed = moves.length === 0 ? initial.reviewed : undefined
  const chess = new Chess(fen)
  const [recommendation, reply] = initial.line
  const demonstration = question === 'move' && moves.length === 0 ? recommendation
    : question === 'reply' && moves.length === 1 && lastMove?.lan === recommendation?.lan ? reply
    : undefined

  function answer() {
    if (chess.isCheckmate()) return 'The king is in check and has no legal escape. This is checkmate.'
    if (chess.isStalemate()) return 'There are no legal moves and the king is safe from check. This is stalemate.'
    if (question === 'move') return 'Open a position with completed analysis in Analysis Lab to see a verified suggestion.'
    if (question === 'reply') {
      if (moves.length === 0 && reply) return 'Play the highlighted move to see one reply Stockfish considered.'
      return 'There is no verified reply for this position. Open a position with completed analysis in Analysis Lab to study a continuation.'
    }
    if (chess.inCheck()) return 'Find the king under attack. Look for a safe square, a way to block the attack, or a capture that stops it.'
    if (lastMove?.captured) return 'The last move captured a ' + pieceNames[lastMove.captured] + '. Look at the highlighted destination and check whether the piece there can be captured in return.'
    return 'Before moving, look for checks and captures. Then ask whether the piece you want to move will be safe on its new square.'
  }

  const hint = demonstration ?? (question === 'reply' && moves.length === 0 && reply ? recommendation : undefined)
  return (
    <div className="analysis-grid">
      <section className="board-panel" aria-label="Coach practice board">
        <div className="board-status"><strong>{colorName(chess.turn())} to move</strong></div>
        <MoveBoard key={fen} fen={fen} orientation={initial.orientation} enabled={!chess.isCheckmate() && !chess.isStalemate()}
          lastMove={lastMove ?? reviewed?.move}
          classification={preferences.moveClassifications && preferences.boardClassifications ? reviewed?.classification : undefined}
          teaching={hint} onMove={(move) => setMoves([...moves, move])} />
        <div className="board-controls">
          <button type="button" className="chess-button" disabled={!moves.length} onClick={() => setMoves([])}>Reset position</button>
          <a className="chess-button" href="#analysis">Analysis Lab</a>
        </div>
      </section>
      <section className="panel engine-panel" aria-label="Offline Coach">
        <h2>Offline Coach</h2>
        {reviewed && <p className="engine-summary">{classificationLabel(reviewed.classification, preferences.language)}</p>}
        <div className="engine-actions" aria-label="Suggested questions">
          {Object.entries(questions).map(([id, label]) =>
            <button key={id} type="button" className="chess-button" aria-pressed={question === id}
              onClick={() => setQuestion(id as Question)}>{label}</button>)}
        </div>
        {demonstration ? <TeachingInstruction move={demonstration} waiting={false} />
          : <p className="engine-summary" role="status">{answer()}</p>}
        {initial.comparisonMove && !moves.length && <details>
          <summary>Stockfish evidence</summary>
          <button type="button" className="chess-button" disabled={explanation.busy} onClick={() => {
            const move = initial.comparisonMove
            if (move) void explanation.run((id) => ExplainVerifiedMoveOffline(id, initial.fen, move, 'Plan'))
          }}>Explain the plan</button>
          {explanation.busy && <button type="button" className="chess-button" onClick={explanation.cancel}>Cancel</button>}
          {explanation.error && <p role="alert">{explanation.error}</p>}
          {explanation.result && <ul>{explanation.result.facts.map((fact) => <li key={fact}>{fact}</li>)}</ul>}
        </details>}
      </section>
    </div>
  )
}
