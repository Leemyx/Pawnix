import { useState } from 'react'
import { Chess } from 'chess.js'
import { Chessboard } from './Chessboard'
import { checkExercises, checkResult } from './checkExercises'

const answers = ['Check', 'Checkmate', 'Stalemate'] as const

export function CheckLesson() {
  const [step, setStep] = useState(0)
  const [answer, setAnswer] = useState<(typeof answers)[number]>()
  const exercise = checkExercises[step]
  const position = new Chess(exercise.fen)
  const board = position.board().flat().filter((piece) => piece !== null)
  const pieces = new Map(board.map((piece) => [piece.square, piece]))
  const king = board.find((piece) => piece.color === position.turn() && piece.type === 'k')?.square
  const solved = Boolean(answer && answer === checkResult(position))
  const escapes = solved ? new Set(position.moves({ verbose: true }).map((move) => move.to)) : undefined
  const finished = step === checkExercises.length - 1

  return <div className="analysis-grid">
    <section className="board-panel" aria-label="Check practice board">
      <Chessboard pieces={pieces} orientation="w" selected={king} legalTargets={escapes}
        checkedKing={solved && position.isCheck() ? king : undefined} />
    </section>
    <section className="analysis-side board-panel" aria-label="Exercise instructions">
      <h2>Exercise {step + 1} of {checkExercises.length}</h2>
      <p>Black to move. Look at the highlighted king. Is its square under attack? Can Black make a legal move?</p>
      <div className="coordinate-actions" role="group" aria-label="Position choices">
        {answers.map((choice) => <button className="chess-button" type="button" key={choice}
          disabled={solved} aria-pressed={choice === answer} onClick={() => setAnswer(choice)}>{choice}</button>)}
      </div>
      <p role="status">
        {solved ? (finished ? 'Lesson complete. ' : 'Correct. ') + exercise.explanation
          : answer ? 'Try again. Trace the queen’s lines and look for a safe square the king can reach.'
          : 'Choose Check, Checkmate, or Stalemate.'}
      </p>
      <div>
        <button className="chess-button" type="button" disabled={!solved} onClick={() => {
          setStep(finished ? 0 : step + 1)
          setAnswer(undefined)
        }}>{finished ? 'Practice again' : 'Next exercise'}</button>
      </div>
      <details>
        <summary>What do the choices mean?</summary>
        <p>In check, the king is attacked and the player can still get it to safety. In checkmate, the king is attacked and cannot be saved. In stalemate, the king is safe and the player has no legal move.</p>
      </details>
    </section>
  </div>
}
