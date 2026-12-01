import { Chess, type Move } from 'chess.js'
import { pieceNames } from './study.ts'

export function firstTrainingHint(fen: string, played: string, solution: Move) {
  const position = new Chess(fen)
  if (position.isCheck()) return 'Your king is under attack. Look for a move that gets it to safety.'

  try {
    const previous = position.move(played)
    if (position.moves({ verbose: true }).some((reply) =>
      reply.captured === (previous.promotion ?? previous.piece) &&
      (reply.isEnPassant() ? reply.to[0] + reply.from[1] : reply.to) === previous.to)) {
      return 'After the original move, the opponent could capture the piece that moved. Check what the opponent can capture after each move you consider.'
    }
  } catch {
    // Older exercises can lack a usable record of the original move.
  }

  if (solution.san.endsWith('#') || solution.san.endsWith('+')) {
    return 'Look for a move that attacks the opposing king.'
  }
  if (solution.captured) return 'Look for a way to capture an opposing ' + pieceNames[solution.captured] + '.'
  return 'Before moving, look at which pieces each side can attack and which squares your king needs to stay safe.'
}
