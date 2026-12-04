import { useState } from 'react'
import { Chess, type Move, type PieceSymbol, type Square } from 'chess.js'
import { MoveBoard } from './MoveBoard'
import { pieceNames } from './study'

export type PieceExercise = {
  fen: string
  target: Square
  promotion?: Move['promotion']
  instruction: string
  explanation: string
  resultArrow?: { from: Square; to: Square }
}

export function PieceLesson({ piece, rule, exercises }: {
  piece: PieceSymbol
  rule: string
  exercises: readonly PieceExercise[]
}) {
  const [step, setStep] = useState(0)
  const [retry, setRetry] = useState('')
  const [completedMove, setCompletedMove] = useState<Move>()
  const exercise = exercises[step]
  const finished = Boolean(completedMove) && step === exercises.length - 1
  const name = pieceNames[piece]

  function tryMove(move: Move) {
    if (move.piece === piece && move.to === exercise.target &&
        (!exercise.promotion || move.promotion === exercise.promotion)) setCompletedMove(move)
    else setRetry(new Chess(move.after).isStalemate()
      ? 'That move would leave the opposing king without a legal move while it is safe. This is stalemate. Try again.'
      : 'That move is legal. Try again to meet the exercise goal.')
  }

  function advance() {
    setStep(finished ? 0 : step + 1)
    setRetry('')
    setCompletedMove(undefined)
  }

  return <div className="analysis-grid">
    <section className="board-panel" aria-label={name + ' practice board'}>
      <MoveBoard key={step} fen={completedMove?.after ?? exercise.fen} orientation="w"
        enabled={!completedMove} lastMove={completedMove} hint={completedMove ? exercise.resultArrow : undefined} onMove={tryMove} />
    </section>
    <section className="analysis-side board-panel" aria-label="Exercise instructions">
      <h2>Exercise {step + 1} of {exercises.length}</h2>
      <p>{rule}</p>
      <p>{exercise.instruction}</p>
      <p role="status">
        {completedMove
          ? (finished ? 'Lesson complete. ' : 'Correct. ') + exercise.explanation
          : retry || `Select the ${name} to see its legal moves.`}
      </p>
      <div>
        <button className="chess-button" type="button" disabled={!completedMove} onClick={advance}>
          {finished ? 'Practice again' : 'Next exercise'}
        </button>
      </div>
    </section>
  </div>
}
