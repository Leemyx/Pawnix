import type { PieceExercise } from './PieceLesson'

export const castlingExercises: readonly PieceExercise[] = [
  {
    fen: '4k3/8/8/8/8/8/8/4K2R w K - 0 1',
    target: 'g1',
    instruction: 'lessonCastleShortPrompt',
    explanation: 'lessonCastleShortResult',
  },
  {
    fen: '4k3/8/8/8/8/8/8/R3K3 w Q - 0 1',
    target: 'c1',
    instruction: 'lessonCastleLongPrompt',
    explanation: 'lessonCastleLongResult',
  },
]

export const promotionExercises: readonly PieceExercise[] = [
  {
    fen: '7k/3P4/8/8/8/8/8/K7 w - - 0 1',
    target: 'd8',
    instruction: 'promotionStart',
    explanation: 'promotionStartResult',
  },
  {
    fen: '8/k1P5/2K5/8/8/8/8/8 w - - 0 1',
    target: 'c8',
    promotion: 'r',
    instruction: 'promotionChallenge',
    explanation: 'promotionChallengeResult',
  },
]

export const enPassantExercises: readonly PieceExercise[] = [
  {
    fen: '7k/8/8/3pP3/8/8/8/K7 w - d6 0 2',
    target: 'd6',
    instruction: 'lessonEnPassantPrompt',
    explanation: 'lessonEnPassantResult',
  },
]
