import type { PieceExercise } from './PieceLesson'

export const forkExercises: readonly PieceExercise[] = [
  {
    fen: '8/k7/3q4/8/8/2N5/8/K7 w - - 0 1',
    target: 'b5',
    instruction: 'lessonForkPrompt',
    explanation: 'lessonForkResult',
  },
]

export const backRankExercises: readonly PieceExercise[] = [
  {
    fen: '6k1/5ppp/8/8/8/8/8/K3R3 w - - 0 1',
    target: 'e8',
    instruction: 'lessonBackRankPrompt',
    explanation: 'lessonBackRankResult',
  },
]

export const pinExercises: readonly PieceExercise[] = [
  {
    fen: '5k2/4n3/8/8/8/8/1B6/K7 w - - 0 1',
    target: 'a3',
    instruction: 'lessonPinPrompt',
    explanation: 'lessonPinResult',
    resultArrow: { from: 'a3', to: 'e7' },
  },
]

export const skewerExercises: readonly PieceExercise[] = [
  {
    fen: '8/4q3/8/4k3/8/8/8/R6K w - - 0 1',
    target: 'e1',
    instruction: 'lessonSkewerPrompt',
    explanation: 'lessonSkewerResult',
    resultArrow: { from: 'e1', to: 'e5' },
  },
]
