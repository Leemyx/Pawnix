import { useState } from 'react'
import type { Move } from 'chess.js'
import { MoveBoard } from './MoveBoard'
import { pieceNames } from './study'

export function TrainingContinuation({ moves, onBack }: { moves: readonly Move[]; onBack: () => void }) {
  const [index, setIndex] = useState(2)
  const [retry, setRetry] = useState(false)
  const [finished, setFinished] = useState(false)
  const previous = moves[index - 1]
  const target = moves[index]

  function tryMove(move: Move) {
    if (move.lan !== target.lan) {
      setRetry(true)
      return
    }
    setRetry(false)
    if (moves[index + 2]) setIndex(index + 2)
    else setFinished(true)
  }

  return <div className="training-board-wrap">
    <h3>Practice the continuation</h3>
    <p role="status">{finished ? 'Continuation complete.' : retry
      ? 'That move is legal. Try to find the move Stockfish played in the saved line.'
      : 'Stockfish replied with ' + previous.san + '. Find the next move.'}</p>
    <MoveBoard key={index} fen={finished ? target.after : target.before} orientation={target.color}
      enabled={!finished} lastMove={finished ? target : previous} onMove={tryMove} />
    {!finished && <details key={'hint-' + index}>
      <summary>Hint</summary>
      <p>Look for a move with your {pieceNames[target.piece]}.</p>
    </details>}
    <div className="coordinate-actions">
      <button className="chess-button" type="button" onClick={onBack}>Back to exercise</button>
      {finished && <button className="chess-button" type="button" onClick={() => {
        setIndex(2)
        setFinished(false)
      }}>Practice again</button>}
    </div>
  </div>
}
