import { useState } from 'react'
import { SQUARES, type Color, type Piece, type Square } from 'chess.js'
import { Chessboard } from './Chessboard'

const emptyBoard = new Map<Square, Piece>()

function chooseSquare(previous?: Square) {
  const choices = SQUARES.filter((square) => square !== previous)
  return choices[Math.floor(Math.random() * choices.length)]
}

export function CoordinateTrainer() {
  const [target, setTarget] = useState(chooseSquare)
  const [guess, setGuess] = useState<Square>()
  const [orientation, setOrientation] = useState<Color>('w')
  const [showCoordinates, setShowCoordinates] = useState(true)
  const solved = guess === target

  function nextSquare() {
    setTarget(chooseSquare(target))
    setGuess(undefined)
  }

  return <div className="analysis-grid">
    <section className="board-panel" aria-label="Practice board">
      <Chessboard pieces={emptyBoard} orientation={orientation} coordinates={showCoordinates}
        selected={guess} onSelect={(square) => { if (!solved) setGuess(square) }} />
    </section>
    <section className="analysis-side board-panel" aria-labelledby="coordinate-target">
      <h2 id="coordinate-target">Find square {target}</h2>
      <p>Start with the letter along the bottom. Follow its column to the number marked on the left.</p>
      <p role="status">
        {solved ? `Correct. You found ${target}.` : guess ? `You picked ${guess}. Try again.` : 'Choose a square on the board.'}
      </p>
      <label className="coordinates-toggle">
        <input type="checkbox" checked={showCoordinates} onChange={(event) => setShowCoordinates(event.target.checked)} />
        Show letters and numbers
      </label>
      <div className="coordinate-actions">
        <button className="chess-button" type="button" onClick={() => setOrientation(orientation === 'w' ? 'b' : 'w')}>
          Flip board
        </button>
        <button className="chess-button" type="button" onClick={nextSquare} disabled={!solved}>Next square</button>
      </div>
    </section>
  </div>
}
