import type { PieceExercise } from './PieceLesson'

export const rookMateExercises: readonly PieceExercise[] = [
  {
    fen: '4k3/8/4K3/8/8/8/8/R7 w - - 0 1',
    target: 'a8',
    instruction: 'lessonRookMateTopPrompt',
    explanation: 'lessonRookMateTopResult',
    resultArrow: { from: 'a8', to: 'e8' },
  },
  {
    fen: '8/8/8/5K1k/8/8/8/R7 w - - 0 1',
    target: 'h1',
    instruction: 'lessonRookMateRightPrompt',
    explanation: 'lessonRookMateRightResult',
    resultArrow: { from: 'h1', to: 'h5' },
  },
]

export const queenMateExercises: readonly PieceExercise[] = [
  {
    fen: 'k7/2Q5/2K5/8/8/8/8/8 w - - 0 1',
    target: 'b7',
    instruction: 'lessonQueenMatePrompt',
    explanation: 'lessonQueenMateResult',
    resultArrow: { from: 'b7', to: 'a8' },
  },
]
