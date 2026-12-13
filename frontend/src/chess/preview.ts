import { Chess, type Color, type Move } from 'chess.js'

export function previewMove(fen: string, line: readonly string[], index: number) {
  try {
    const board = new Chess(fen)
    let move: Move | undefined
    for (let i = 0; i <= index; i++) {
      const token = line[i]
      move = /^[a-h][1-8][a-h][1-8][qrbn]?$/.test(token)
        ? board.move({ from: token.slice(0, 2), to: token.slice(2, 4), promotion: token[4] })
        : board.move(token, { strict: true })
    }
    return move
  } catch {
    return undefined
  }
}

export function previewCells(move: Move, orientation: Color) {
  const cells = new Chess(move.after).board().flat().map((piece, i) => ({
    piece, square: 'abcdefgh'[i % 8] + (8 - Math.floor(i / 8)),
    light: (i + Math.floor(i / 8)) % 2 === 0,
  }))
  return orientation === 'b' ? cells.reverse() : cells
}
