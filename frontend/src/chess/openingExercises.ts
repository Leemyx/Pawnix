import { DEFAULT_POSITION } from 'chess.js'
import type { PieceExercise } from './PieceLesson'

export const knightDevelopmentExercises: readonly PieceExercise[] = [
  {
    fen: DEFAULT_POSITION,
    target: 'f3',
    instruction: 'lessonDevelopKnightPrompt',
    explanation: 'lessonDevelopKnightResult',
    resultArrow: { from: 'f3', to: 'e5' },
  },
]

export const bishopDevelopmentExercises: readonly PieceExercise[] = [
  {
    fen: 'r1bqkbnr/pppp1ppp/2n5/4p3/4P3/5N2/PPPP1PPP/RNBQKB1R w KQkq - 2 3',
    target: 'c4',
    instruction: 'lessonDevelopBishopPrompt',
    explanation: 'lessonDevelopBishopResult',
    resultArrow: { from: 'c4', to: 'f7' },
  },
]
