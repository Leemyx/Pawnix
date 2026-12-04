import type { Chess } from 'chess.js'

export const checkExercises = [
  { fen: 'k7/8/Q1K5/8/8/8/8/8 b - - 0 1',
    explanation: 'lessonCheckCheckEscape' },
  { fen: 'k7/2Q5/2K5/8/8/8/8/8 b - - 0 1',
    explanation: 'lessonCheckPat' },
  { fen: 'k7/1Q6/2K5/8/8/8/8/8 b - - 0 1',
    explanation: 'lessonCheckMate' },
] as const

export function checkResult(position: Chess) {
  if (position.isCheckmate()) return 'Checkmate'
  if (position.isStalemate()) return 'Stalemate'
  if (position.isCheck()) return 'Check'
  return undefined
}
