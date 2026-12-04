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
  { piece: 'n', name: 'lessonChoiceKnight', exercises: knightExercises,
    rule: 'lessonChoiceKnightRule' },
  { piece: 'q', name: 'lessonChoiceQueen', exercises: queenExercises,
    rule: 'lessonChoiceQueenRule' },
  { piece: 'k', name: 'lessonChoiceKing', exercises: kingExercises,
    rule: 'lessonChoiceKingRule' },
  { piece: 'p', name: 'lessonChoicePawn', exercises: pawnExercises,
    rule: 'lessonChoicePawnRule' },
] as const

const specialLessons = [
  { piece: 'k', name: 'lessonChoiceCastling', exercises: castlingExercises,
    rule: 'lessonChoiceCastlingRule' },
  { piece: 'p', name: 'promotion', exercises: promotionExercises,
    rule: 'promotionRule' },
  { piece: 'p', name: 'lessonChoiceEnPassant', exercises: enPassantExercises,
    rule: 'lessonChoiceEnPassantRule' },
] as const

const tacticalLessons = [
  { piece: 'n', name: 'lessonChoiceFork', exercises: forkExercises,
    rule: 'lessonChoiceForkRule' },
  { piece: 'r', name: 'lessonChoiceBackRank', exercises: backRankExercises,
    rule: 'lessonChoiceBackRankRule' },
  { piece: 'b', name: 'lessonChoicePin', exercises: pinExercises,
    rule: 'lessonChoicePinRule' },
  { piece: 'r', name: 'lessonChoiceSkewer', exercises: skewerExercises,
    rule: 'lessonChoiceSkewerRule' },
] as const

const endgameLessons = [
  { piece: 'r', name: 'lessonChoiceRookMate', exercises: rookMateExercises,
    rule: 'lessonChoiceRookMateRule' },
  { piece: 'q', name: 'lessonChoiceQueenMate', exercises: queenMateExercises,
    rule: 'lessonChoiceQueenMateRule' },
] as const

const openingLessons = [
  { piece: 'n', name: 'lessonChoiceDevelopKnight', exercises: knightDevelopmentExercises,
    rule: 'lessonChoiceDevelopKnightRule' },
  { piece: 'b', name: 'lessonChoiceDevelopBishop', exercises: bishopDevelopmentExercises,
    rule: 'lessonChoiceDevelopBishopRule' },
] as const

const lessonGroups = { pieces: lessons, special: specialLessons, tactics: tacticalLessons, endgames: endgameLessons, openings: openingLessons }

export function PieceLessons({ group = 'pieces' }: { group?: keyof typeof lessonGroups }) {
  const { preferences: { language } } = usePreferences()
  const [index, setIndex] = useState(0)
  const choices = lessonGroups[group]
  const { piece, name, rule, exercises } = choices[index]

  return <div className="analysis-side">
    <div className="coordinate-actions" role="group" aria-label={message(language, 'lessonChoose')}>
      {choices.map((lesson, position) =>
        <button key={lesson.name} className="chess-button" type="button"
          aria-pressed={position === index} onClick={() => setIndex(position)}>
          {message(language, lesson.name)}
        </button>)}
    </div>
    <PieceLesson key={name} piece={piece} rule={rule} exercises={exercises} />
  </div>
}
