import { useState } from 'react'
import { message } from '../localization'
import { usePreferences } from '../preferencesContext'
import { PieceLesson } from './PieceLesson'
import { knightExercises, queenExercises, kingExercises, pawnExercises } from './basicPieceExercises'
import { castlingExercises, promotionExercises, enPassantExercises } from './specialMoveExercises'
import { forkExercises, backRankExercises, pinExercises, skewerExercises } from './tacticalExercises'
import { rookMateExercises, queenMateExercises } from './endgameExercises'
import { knightDevelopmentExercises, bishopDevelopmentExercises } from './openingExercises'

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
    rule: { message: 'promotionRule' } },
  { piece: 'p', name: 'En passant', exercises: enPassantExercises,
    rule: 'If an enemy pawn advances two squares and lands beside yours, you can capture it as if it had advanced one square.' },
] as const

const tacticalLessons = [
  { piece: 'n', name: 'Knight fork', exercises: forkExercises,
    rule: 'A fork happens when one piece attacks two targets at once.' },
  { piece: 'r', name: 'Back-rank mate', exercises: backRankExercises,
    rule: 'A rook can checkmate along the last row when the king has no way out.' },
  { piece: 'b', name: 'Pin to the king', exercises: pinExercises,
    rule: 'A pin to the king happens when a piece cannot move away without exposing its king to check.' },
  { piece: 'r', name: 'Skewer', exercises: skewerExercises,
    rule: 'In a skewer, the piece in front moves away and exposes the piece behind it.' },
] as const

const endgameLessons = [
  { piece: 'r', name: 'King and rook', exercises: rookMateExercises,
    rule: 'To mate with a king and rook, the rook checks along the edge while your king guards the escape squares.' },
  { piece: 'q', name: 'King and queen', exercises: queenMateExercises,
    rule: 'Checkmate requires the opposing king to be in check with no legal reply. With no check and no legal move, the position is stalemate.' },
] as const

const openingLessons = [
  { piece: 'n', name: 'Develop a knight', exercises: knightDevelopmentExercises,
    rule: 'Developing a piece means moving it from its starting square to a place where it can help.' },
  { piece: 'b', name: 'Develop a bishop', exercises: bishopDevelopmentExercises,
    rule: 'An open diagonal helps your bishop reach across the board.' },
] as const

const lessonGroups = { pieces: lessons, special: specialLessons, tactics: tacticalLessons, endgames: endgameLessons, openings: openingLessons }

export function PieceLessons({ group = 'pieces' }: { group?: keyof typeof lessonGroups }) {
  const { preferences: { language } } = usePreferences()
  const [index, setIndex] = useState(0)
  const choices = lessonGroups[group]
  const { piece, name, rule, exercises } = choices[index]

  return <div className="analysis-side">
    <div className="coordinate-actions" role="group" aria-label="Choose a lesson">
      {choices.map((lesson, position) =>
        <button key={lesson.name} className="chess-button" type="button"
          aria-pressed={position === index} onClick={() => setIndex(position)}>
          {lesson.name === 'Promotion' ? message(language, 'promotion') : lesson.name}
        </button>)}
    </div>
    <PieceLesson key={name} piece={piece} rule={rule} exercises={exercises} />
  </div>
}
