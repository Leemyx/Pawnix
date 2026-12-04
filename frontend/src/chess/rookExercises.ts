import type { PieceExercise } from './PieceLesson'

export const rookExercises: readonly PieceExercise[] = [
  {
    fen: '7k/8/8/8/3R4/8/8/K7 w - - 0 1',
    target: 'd7',
    instruction: 'lessonRookFilePrompt',
    explanation: 'lessonRookFileResult',
  },
  {
    fen: '7k/8/8/8/3R4/8/8/K7 w - - 0 1',
    target: 'g4',
    instruction: 'lessonRookRowPrompt',
    explanation: 'lessonRookRowResult',
  },
  {
    fen: '7k/8/3n4/8/3R4/3P4/8/K7 w - - 0 1',
    target: 'd6',
    instruction: 'lessonRookCapturePrompt',
    explanation: 'lessonRookCaptureResult',
  },
]
