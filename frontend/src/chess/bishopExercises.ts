import type { PieceExercise } from './PieceLesson'

export const bishopExercises: readonly PieceExercise[] = [
  {
    fen: '8/7k/8/8/3B4/8/8/K7 w - - 0 1',
    target: 'b6',
    instruction: 'Move the white bishop two squares diagonally up and left to b6.',
    explanation: 'The bishop moved left and up by the same number of squares. It stayed on a dark square.',
  },
  {
    fen: '8/7k/5n2/8/3B4/2P5/8/K7 w - - 0 1',
    target: 'f6',
    instruction: 'Use the white bishop to capture the black knight.',
    explanation: 'The bishop landed on the knight’s square. In the other direction, the white pawn blocks the diagonal.',
  },
]
