import { useState } from 'react'
import { PieceLesson } from './PieceLesson'
import { knightExercises, queenExercises, kingExercises, pawnExercises } from './basicPieceExercises'

const lessons = [
  { piece: 'n', name: 'Knight', exercises: knightExercises,
    rule: 'A knight moves two squares in one direction and one square sideways. It can jump over pieces.' },
  { piece: 'q', name: 'Queen', exercises: queenExercises,
    rule: 'A queen moves along a row, a column, or a diagonal until a piece blocks its path.' },
  { piece: 'k', name: 'King', exercises: kingExercises,
    rule: 'A king moves one square in any direction, as long as the destination is safe.' },
  { piece: 'p', name: 'Pawn', exercises: pawnExercises,
    rule: 'A pawn moves straight toward the other side of the board and captures one square diagonally forward.' },
] as const

export function PieceLessons() {
  const [index, setIndex] = useState(0)
  const { piece, rule, exercises } = lessons[index]

  return <div className="analysis-side">
    <div className="coordinate-actions" role="group" aria-label="Choose a piece lesson">
      {lessons.map((lesson, position) =>
        <button key={lesson.piece} className="chess-button" type="button"
          aria-pressed={position === index} onClick={() => setIndex(position)}>
          {lesson.name}
        </button>)}
    </div>
    <PieceLesson key={piece} piece={piece} rule={rule} exercises={exercises} />
  </div>
}
