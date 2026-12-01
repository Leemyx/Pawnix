import { Chess } from 'chess.js'

export function trainingContinuation(fen: string, solution: string, line: readonly string[]) {
  if (line.length < 3) return
  const position = new Chess(fen)
  try {
    const moves = line.map((san) => position.move(san, { strict: true }))
    if (moves[0].lan === solution) return moves
  } catch {
    // Old records can contain a continuation that the current rules cannot replay.
  }
}
