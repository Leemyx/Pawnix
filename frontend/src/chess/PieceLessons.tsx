import { useState } from 'react'
import { PieceLesson } from './PieceLesson'
import { knightExercises, queenExercises, kingExercises, pawnExercises } from './basicPieceExercises'
import { castlingExercises, promotionExercises, enPassantExercises } from './specialMoveExercises'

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

const specialLessons = [
  { piece: 'k', name: 'Castling', exercises: castlingExercises,
    rule: 'Castling requires an unmoved king and rook, a clear path between them, and a king that starts, crosses, and lands on safe squares.' },
  { piece: 'p', name: 'Promotion', exercises: promotionExercises,
    rule: 'When a pawn reaches the last row, it becomes a queen, rook, bishop, or knight of your choice.' },
  { piece: 'p', name: 'En passant', exercises: enPassantExercises,
    rule: 'If an enemy pawn advances two squares and lands beside yours, you can capture it as if it had advanced one square.' },
] as const

export function PieceLessons({ special = false }: { special?: boolean }) {
  const [index, setIndex] = useState(0)
  const choices = special ? specialLessons : lessons
  const { piece, name, rule, exercises } = choices[index]

  return <div className="analysis-side">
    <div className="coordinate-actions" role="group" aria-label="Choose a lesson">
      {choices.map((lesson, position) =>
        <button key={lesson.name} className="chess-button" type="button"
          aria-pressed={position === index} onClick={() => setIndex(position)}>
          {lesson.name}
        </button>)}
    </div>
    <PieceLesson key={name} piece={piece} rule={rule} exercises={exercises} />
  </div>
}
