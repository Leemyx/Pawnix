import type { Chess } from 'chess.js'

export const checkExercises = [
  { fen: 'k7/8/Q1K5/8/8/8/8/8 b - - 0 1',
    explanation: 'The queen attacks the king along the left edge. The king can still escape to b8.' },
  { fen: 'k7/2Q5/2K5/8/8/8/8/8 b - - 0 1',
    explanation: 'The king’s square is safe, but all three neighboring squares are attacked. Black has no legal move, so the game is a draw.' },
  { fen: 'k7/1Q6/2K5/8/8/8/8/8 b - - 0 1',
    explanation: 'The queen attacks the king and covers its escape squares. White’s king protects the queen, so Black cannot capture it.' },
] as const

export function checkResult(position: Chess) {
  if (position.isCheckmate()) return 'Checkmate'
  if (position.isStalemate()) return 'Stalemate'
  if (position.isCheck()) return 'Check'
  return undefined
}
