import type { PieceExercise } from './PieceLesson'

export const forkExercises: readonly PieceExercise[] = [
  {
    fen: '8/k7/3q4/8/8/2N5/8/K7 w - - 0 1',
    target: 'b5',
    instruction: 'Find a knight move that attacks the black king and queen at the same time.',
    explanation: 'The knight on b5 attacks the king on a7 and the queen on d6. Black must answer the check before saving the queen.',
  },
]

export const backRankExercises: readonly PieceExercise[] = [
  {
    fen: '6k1/5ppp/8/8/8/8/8/K3R3 w - - 0 1',
    target: 'e8',
    instruction: 'Use the rook to checkmate in one move. Look at the three pawns in front of the black king.',
    explanation: 'The rook attacks across the king’s back row. Black’s own pawns block every escape toward the center.',
  },
]

export const pinExercises: readonly PieceExercise[] = [
  {
    fen: '5k2/4n3/8/8/8/8/1B6/K7 w - - 0 1',
    target: 'a3',
    instruction: 'Move the bishop so it attacks the black knight with the black king directly behind it.',
    explanation: 'The arrow leads from the bishop to the knight. The king is next on the same diagonal. Moving the knight would expose the king to check, so the knight has no legal moves.',
    resultArrow: { from: 'a3', to: 'e7' },
  },
]

export const skewerExercises: readonly PieceExercise[] = [
  {
    fen: '8/4q3/8/4k3/8/8/8/R6K w - - 0 1',
    target: 'e1',
    instruction: 'Use the rook to check the king along the same column as the black queen.',
    explanation: 'The king must step off the rook’s line. Then the rook can capture the queen behind it.',
    resultArrow: { from: 'e1', to: 'e5' },
  },
]
