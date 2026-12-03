import type { PieceExercise } from './PieceLesson'

export const rookMateExercises: readonly PieceExercise[] = [
  {
    fen: '4k3/8/4K3/8/8/8/8/R7 w - - 0 1',
    target: 'a8',
    instruction: 'The black king is on the top edge. Use the rook to give checkmate in one move.',
    explanation: 'The rook checks along the top row. Your king guards the three squares the black king could use to step away from the edge.',
    resultArrow: { from: 'a8', to: 'e8' },
  },
  {
    fen: '8/8/8/5K1k/8/8/8/R7 w - - 0 1',
    target: 'h1',
    instruction: 'This time the black king is on the right edge. Use the same idea to checkmate in one move.',
    explanation: 'The rook checks up the right edge. Your king covers the squares next to that edge, so the black king cannot escape.',
    resultArrow: { from: 'h1', to: 'h5' },
  },
]
