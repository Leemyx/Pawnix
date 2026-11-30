import { Chess, SQUARES, type Color, type Move, type Piece, type Square } from 'chess.js'

export type Premove = { from: Square; to: Square; promotion?: 'q' | 'r' | 'b' | 'n' }
export const premovePromotions = ['q', 'r', 'b', 'n'] as const

// Occupancy and check can change before this move is played.
export function premoveTargets(from: Square, piece: Piece) {
  return SQUARES.filter((to) => {
    const dx = Math.abs(from.charCodeAt(0) - to.charCodeAt(0))
    const dy = Number(to[1]) - Number(from[1])
    if (dx === 0 && dy === 0) return false
    switch (piece.type) {
      case 'p': {
        const direction = piece.color === 'w' ? 1 : -1
        return (dy === direction && dx <= 1) ||
          (dx === 0 && dy === 2 * direction && from[1] === (piece.color === 'w' ? '2' : '7'))
      }
      case 'n': return dx * Math.abs(dy) === 2
      case 'b': return dx === Math.abs(dy)
      case 'r': return dx === 0 || dy === 0
      case 'q': return dx === 0 || dy === 0 || dx === Math.abs(dy)
      case 'k': return Math.max(dx, Math.abs(dy)) <= 1 ||
        (dy === 0 && dx === 2 && from === (piece.color === 'w' ? 'e1' : 'e8'))
    }
  })
}

export function resolvePremove(fen: string, color: Color, queued: Premove): Move | undefined {
  const board = new Chess(fen)
  if (board.turn() !== color) return undefined
  return board.moves({ square: queued.from, verbose: true }).find((move) => move.to === queued.to && move.promotion === queued.promotion)
}
