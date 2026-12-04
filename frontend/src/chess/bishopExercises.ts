import type { PieceExercise } from './PieceLesson'

export const bishopExercises: readonly PieceExercise[] = [
  {
    fen: '8/7k/8/8/3B4/8/8/K7 w - - 0 1',
    target: 'b6',
    instruction: 'lessonBishopDiagonalPrompt',
    explanation: 'lessonBishopDiagonalResult',
  },
  {
    fen: '8/7k/5n2/8/3B4/2P5/8/K7 w - - 0 1',
    target: 'f6',
    instruction: 'lessonBishopCapturePrompt',
    explanation: 'lessonBishopCaptureResult',
  },
]
