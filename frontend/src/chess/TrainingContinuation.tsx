import { useState } from 'react'
import type { Move } from 'chess.js'
import { MoveBoard } from './MoveBoard'
import { boardPieceNames } from './pieceLabels'
import { message } from '../localization'
import { usePreferences } from '../preferencesContext'

export function TrainingContinuation({ moves, onBack }: { moves: readonly Move[]; onBack: () => void }) {
  const { preferences: { language } } = usePreferences()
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
    <h3>{message(language, 'drillPractice')}</h3>
    <p role="status">{finished ? message(language, 'drillFinished') : retry
      ? message(language, 'drillOther')
      : message(language, 'drillFollow', { move: previous.san })}</p>
    <MoveBoard key={index} fen={finished ? target.after : target.before} orientation={target.color}
      enabled={!finished} lastMove={finished ? target : previous} onMove={tryMove} />
    {!finished && <details key={'hint-' + index}>
      <summary>{message(language, 'drillHint')}</summary>
      <p>{message(language, 'drillPiece', { piece: message(language, boardPieceNames[target.color][target.piece]) })}</p>
    </details>}
    <div className="coordinate-actions">
      <button className="chess-button" type="button" onClick={onBack}>{message(language, 'drillBackExercise')}</button>
      {finished && <button className="chess-button" type="button" onClick={() => {
        setIndex(2)
        setFinished(false)
      }}>{message(language, 'drillAgain')}</button>}
    </div>
  </div>
}
