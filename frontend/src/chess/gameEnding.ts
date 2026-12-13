import { Chess } from 'chess.js'

export function gameEnding(pgn: string, plies: number) {
  try {
    const board = new Chess()
    board.loadPgn(pgn)
    // Count plies from FEN counters without replaying the whole game for SAN.
    const initial = board.getHeaders().FEN?.split(/\s+/)
    const start = initial ? Number(initial[5]) * 2 + Number(initial[1] === 'b') : 2
    const end = board.moveNumber() * 2 + Number(board.turn() === 'b')
    if (end - start !== plies) return
    const cells = board.board().flat()
    const last = board.undo()
    return { cells, from: last?.from, to: last?.to, san: last?.san }
  } catch {
    return undefined
  }
}

export type Ending = NonNullable<ReturnType<typeof gameEnding>>
