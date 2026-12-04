import type { PieceExercise } from './PieceLesson'

export const knightExercises: readonly PieceExercise[] = [
  {
    fen: '7k/8/8/3P4/3NP3/8/8/K7 w - - 0 1',
    target: 'f5',
    instruction: 'lessonKnightJumpPrompt',
    explanation: 'lessonKnightJumpResult',
  },
  {
    fen: '7k/8/4b3/3P4/3NP3/8/8/K7 w - - 0 1',
    target: 'e6',
    instruction: 'lessonKnightCapturePrompt',
    explanation: 'lessonKnightCaptureResult',
  },
]

export const queenExercises: readonly PieceExercise[] = [
  {
    fen: '8/7k/8/8/3Q4/8/8/K7 w - - 0 1',
    target: 'g4',
    instruction: 'lessonQueenRowPrompt',
    explanation: 'lessonQueenRowResult',
  },
  {
    fen: '8/7k/5n2/8/3Q4/8/8/K7 w - - 0 1',
    target: 'f6',
    instruction: 'lessonQueenCapturePrompt',
    explanation: 'lessonQueenCaptureResult',
  },
]

export const kingExercises: readonly PieceExercise[] = [
  {
    fen: '7k/8/7p/8/8/8/8/K7 w - - 0 1',
    target: 'b2',
    instruction: 'lessonKingStepPrompt',
    explanation: 'lessonKingStepResult',
  },
  {
    fen: '7k/8/7p/8/8/8/8/K1b5 w - - 0 1',
    target: 'a2',
    instruction: 'lessonKingSafetyPrompt',
    explanation: 'lessonKingSafetyResult',
  },
]

export const pawnExercises: readonly PieceExercise[] = [
  {
    fen: '7k/8/8/8/8/8/3P4/K7 w - - 0 1',
    target: 'd4',
    instruction: 'lessonPawnAdvancePrompt',
    explanation: 'lessonPawnAdvanceResult',
  },
  {
    fen: '7k/8/8/3pn3/3P4/8/8/K7 w - - 0 1',
    target: 'e5',
    instruction: 'lessonPawnCapturePrompt',
    explanation: 'lessonPawnCaptureResult',
  },
]
