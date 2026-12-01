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
