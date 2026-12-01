import { useState } from 'react'
import type { Move } from 'chess.js'
import { MoveBoard } from './MoveBoard'
import { rookExercises } from './rookExercises'

export function RookLesson() {
  const [step, setStep] = useState(0)
  const [retry, setRetry] = useState(false)
  const [completedMove, setCompletedMove] = useState<Move>()
  const exercise = rookExercises[step]
  const finished = Boolean(completedMove) && step === rookExercises.length - 1

  function tryMove(move: Move) {
    if (move.piece === 'r' && move.to === exercise.target) setCompletedMove(move)
    else setRetry(true)
  }

  function advance() {
    setStep(finished ? 0 : step + 1)
    setRetry(false)
    setCompletedMove(undefined)
  }

  return <div className="analysis-grid">
    <section className="board-panel" aria-label="Rook practice board">
      <MoveBoard key={step} fen={completedMove?.after ?? exercise.fen} orientation="w"
        enabled={!completedMove} lastMove={completedMove} onMove={tryMove} />
    </section>
    <section className="analysis-side board-panel" aria-label="Exercise instructions">
      <h2>Exercise {step + 1} of {rookExercises.length}</h2>
      <p>A rook moves in a straight line along a row or column. Pieces in its path stop it.</p>
      <p>{exercise.instruction}</p>
      <p role="status">
        {completedMove
          ? (finished ? 'Lesson complete. ' : 'Correct. ') + exercise.explanation
          : retry ? 'That move is legal. Try again to meet the exercise goal.' : 'Select the rook to see its legal moves.'}
      </p>
      <div>
        <button className="chess-button" type="button" disabled={!completedMove} onClick={advance}>
          {finished ? 'Practice again' : 'Next exercise'}
        </button>
      </div>
    </section>
  </div>
}
