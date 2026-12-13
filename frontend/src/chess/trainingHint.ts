import { Chess, type Move } from 'chess.js'
import { message, type Language, type Message } from '../localization.ts'
import { boardPieceNames } from './pieceLabels.ts'

const piecePriority = { k: 6, q: 5, r: 4, b: 3, n: 3, p: 1 }

// Only warn about a capture of the piece that actually moved. Test legal
// recaptures after the reply so pinned defenders do not count.
export function risksMovedPiece(previous: Move, replies: Move[]) {
  return replies.some(reply => {
    if (!reply.captured) return false
    const target = reply.isEnPassant() ? reply.to[0] + reply.from[1] : reply.to
    if (target !== previous.to) return false
    if (reply.promotion || piecePriority[reply.piece] < piecePriority[reply.captured]) return true
    return !new Chess(reply.after).moves({ verbose: true }).some(move => move.to === reply.to && move.captured)
  })
}

export function firstTrainingHint(fen: string, played: string, solution: Move, language: Language = 'en') {
  const position = new Chess(fen)
  if (position.isCheck()) return message(language, 'drillCheck')

  try {
    const previous = position.move(played)
    if (position.isStalemate()) return message(language, 'drillAvoidStalemate')
    if (position.isInsufficientMaterial()) return message(language, 'drillAvoidDraw')
    const replies = position.moves({ verbose: true })
    if (replies.some(reply => reply.san.endsWith('#'))) return message(language, 'drillAvoidMate')
    if (risksMovedPiece(previous, replies)) {
      return message(language, 'drillRisk')
    }
  } catch {
    // Older exercises can lack a usable record of the original move.
  }

  if (solution.san.endsWith('#') || solution.san.endsWith('+')) {
    return message(language, 'drillAttack')
  }
  if (solution.captured) return message(language, 'drillCapture', {
    piece: message(language, boardPieceNames[solution.color === 'w' ? 'b' : 'w'][solution.captured]),
  })
  return message(language, 'drillThink')
}

// This function sees only the submitted position. The solution stays hidden.
export function retryCue(submitted: Move | undefined): Message {
  if (!submitted) return 'drillRetry'
  const after = new Chess(submitted.after)
  if (after.isStalemate()) return 'drillStalemate'
  if (after.isInsufficientMaterial()) return 'drillMaterialDraw'
  if (after.moves().some(reply => reply.endsWith('#'))) return 'drillMateRisk'
  return 'drillRetry'
}
