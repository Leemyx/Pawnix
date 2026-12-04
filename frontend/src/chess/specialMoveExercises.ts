import type { PieceExercise } from './PieceLesson'

export const castlingExercises: readonly PieceExercise[] = [
  {
    fen: '4k3/8/8/8/8/8/8/4K2R w K - 0 1',
    target: 'g1',
    instruction: 'Select the white king and move it two squares right to g1.',
    explanation: 'The king moved to g1 and the rook moved next to it on f1. Both pieces moved in a single turn.',
  },
  {
    fen: '4k3/8/8/8/8/8/8/R3K3 w Q - 0 1',
    target: 'c1',
    instruction: 'Select the white king and move it two squares left to c1.',
    explanation: 'The king moved to c1 and the rook moved next to it on d1. The king moves two squares on either side.',
  },
]

export const promotionExercises: readonly PieceExercise[] = [
  {
    fen: '7k/3P4/8/8/8/8/8/K7 w - - 0 1',
    target: 'd8',
    instruction: 'Move the white pawn to the far edge on d8. Choose the piece it will become.',
    explanation: 'The pawn reached the far edge and became the piece you chose. A pawn can become a queen, rook, bishop, or knight.',
  },
  {
    fen: '8/k1P5/2K5/8/8/8/8/8 w - - 0 1',
    target: 'c8',
    promotion: 'r',
    instruction: 'Promote the white pawn on c8. Which piece keeps a win without leaving the black king in stalemate?',
    explanation: 'The rook leaves the black king one legal move, to a6. The rook can then move to a8 for checkmate. A queen would cover a6 too, causing an immediate draw.',
  },
]

export const enPassantExercises: readonly PieceExercise[] = [
  {
    fen: '7k/8/8/3pP3/8/8/8/K7 w - d6 0 2',
    target: 'd6',
    instruction: 'Black just moved the pawn from d7 to d5. Move your pawn diagonally to the empty d6 square it passed over.',
    explanation: 'Your pawn landed on d6 and removed the black pawn from d5. This capture is available only immediately after the opponent’s two-square advance.',
  },
]
