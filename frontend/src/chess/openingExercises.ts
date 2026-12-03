import { DEFAULT_POSITION } from 'chess.js'
import type { PieceExercise } from './PieceLesson'

export const knightDevelopmentExercises: readonly PieceExercise[] = [
  {
    fen: DEFAULT_POSITION,
    target: 'f3',
    instruction: 'Move the knight next to your king so it controls two of the four middle squares.',
    explanation: 'The knight now controls two central squares. The arrow points to one, and the other is one row closer to your side and one column farther left.',
    resultArrow: { from: 'f3', to: 'e5' },
  },
]

export const bishopDevelopmentExercises: readonly PieceExercise[] = [
  {
    fen: 'r1bqkbnr/pppp1ppp/2n5/4p3/4P3/5N2/PPPP1PPP/RNBQKB1R w KQkq - 2 3',
    target: 'c4',
    instruction: 'Develop the bishop next to your king so it attacks the pawn one square down and to the right of the black king.',
    explanation: 'The arrow traces the bishop’s attack toward the pawn. Moving the bishop also clears the last occupied square between your king and rook for castling.',
    resultArrow: { from: 'c4', to: 'f7' },
  },
]
