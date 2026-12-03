import { useState } from 'react'
import { SQUARES, type Color, type Piece, type Square } from 'chess.js'
import { Chessboard } from './Chessboard'
import { message } from '../localization'
import { usePreferences } from '../preferencesContext'

const emptyBoard = new Map<Square, Piece>()

function chooseSquare(previous?: Square) {
  const choices = SQUARES.filter((square) => square !== previous)
  return choices[Math.floor(Math.random() * choices.length)]
}

export function CoordinateTrainer() {
  const { preferences: { language } } = usePreferences()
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
    <section className="board-panel" aria-label={message(language, 'practiceBoard')}>
      <Chessboard pieces={emptyBoard} orientation={orientation} coordinates={showCoordinates}
        selected={guess} onSelect={(square) => { if (!solved) setGuess(square) }} />
    </section>
    <section className="analysis-side board-panel" aria-labelledby="coordinate-target">
      <h2 id="coordinate-target">{message(language, 'findSquare', { square: target })}</h2>
      <p>{message(language, 'coordinateHelp')}</p>
      <p role="status">
        {solved ? message(language, 'foundSquare', { square: target })
          : guess ? message(language, 'incorrectSquare', { square: guess }) : message(language, 'chooseSquare')}
      </p>
      <label className="coordinates-toggle">
        <input type="checkbox" checked={showCoordinates} onChange={(event) => setShowCoordinates(event.target.checked)} />
        {message(language, 'showCoordinates')}
      </label>
      <div className="coordinate-actions">
        <button className="chess-button" type="button" onClick={() => setOrientation(orientation === 'w' ? 'b' : 'w')}>
          {message(language, 'flipBoard')}
        </button>
        <button className="chess-button" type="button" onClick={nextSquare} disabled={!solved}>{message(language, 'nextSquare')}</button>
      </div>
    </section>
  </div>
}
