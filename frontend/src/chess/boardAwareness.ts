import { Chess, type Color, type Move, type Piece, type Square } from 'chess.js'

export type AwarenessCategory = 'immediate-danger' | 'hanging-piece' | 'undefended-piece'
  | 'king-safety' | 'tactical-opportunity'

type BoardPiece = Piece & { square: Square }
type Evidence =
  | { kind: 'check'; attackers: Square[] }
  | { kind: 'capture'; attackers: Square[]; hypothetical: boolean; defenders: Square[] }
  | { kind: 'unprotected'; defenders: Square[] }

export type AwarenessObservation = {
  category: AwarenessCategory
  focus: BoardPiece
  difficulty: 'basic'
  importance: number
  verification: 'legal-move' | 'board-geometry'
  evidence: Evidence
  hintLevels: readonly [1, 2, 3, 4]
}

const piecePriority = { k: 6, q: 5, r: 4, b: 3, n: 3, p: 1 }

function captureTargets(moves: Move[]) {
  const targets = new Map<Square, Square[]>()
  for (const move of moves) {
    if (!move.captured) continue
    const square = move.isEnPassant() ? (move.to[0] + move.from[1]) as Square : move.to
    const attackers = targets.get(square) ?? []
    if (!attackers.includes(move.from)) attackers.push(move.from)
    targets.set(square, attackers)
  }
  return targets
}

export function inspectAwareness(position: Chess): AwarenessObservation[] {
  if (position.isCheckmate() || position.isStalemate() || position.isInsufficientMaterial()) return []
  const side = position.turn()
  const enemy: Color = side === 'w' ? 'b' : 'w'
  const pieces = position.board().flat().filter((piece) => piece !== null)
  const observations: AwarenessObservation[] = []

  function add(category: AwarenessCategory, focus: BoardPiece, importance: number,
    verification: AwarenessObservation['verification'], evidence: Evidence) {
    observations.push({ category, focus, difficulty: 'basic', importance, verification, evidence, hintLevels: [1, 2, 3, 4] })
  }

  if (position.isCheck()) {
    const king = pieces.find((piece) => piece.type === 'k' && piece.color === side)
    if (king) add('king-safety', king, 100, 'board-geometry',
      { kind: 'check', attackers: position.attackers(king.square, enemy) })
    return observations
  }

  // Ask what could be captured if the opponent had the move on this board.
  // En passant belongs to the real side to move and cannot carry over.
  const [placement, , castling, , halfmove, fullmove] = position.fen().split(' ')
  const opponent = new Chess([placement, enemy, castling, '-', halfmove, fullmove].join(' '))
  const threats = captureTargets(opponent.moves({ verbose: true }))
  const captures = captureTargets(position.moves({ verbose: true }))
  for (const piece of pieces) {
    if (piece.type === 'k') continue
    const own = piece.color === side
    const attackers = (own ? threats : captures).get(piece.square)
    const defenders = position.attackers(piece.square, piece.color)
    const priority = piecePriority[piece.type]
    if (attackers && own) {
      add(defenders.length ? 'immediate-danger' : 'hanging-piece', piece,
        (defenders.length ? 52 : 64) + priority, 'legal-move',
        { kind: 'capture', attackers, hypothetical: true, defenders })
    } else if (attackers && !defenders.length) {
      add('tactical-opportunity', piece, 46 + priority, 'legal-move',
        { kind: 'capture', attackers, hypothetical: false, defenders })
    } else if (own && piece.type !== 'p' && !defenders.length) {
      add('undefended-piece', piece, 20 + priority, 'board-geometry',
        { kind: 'unprotected', defenders })
    }
  }
  return observations.sort((a, b) => b.importance - a.importance)
}

export function awarenessRegion(square: Square, orientation: Color) {
  const left = square[0] <= 'd'
  const top = square[1] >= '5'
  return {
    horizontal: left === (orientation === 'w') ? 'left' : 'right',
    vertical: top === (orientation === 'w') ? 'top' : 'bottom',
  } as const
}

export function replayAwarenessLine(fen: string, line: readonly string[]) {
  const position = new Chess(fen)
  const moves: Move[] = []
  for (const uci of line) {
    const move = position.moves({ verbose: true }).find((candidate) => candidate.lan === uci)
    if (!move) return []
    position.move(move)
    moves.push(move)
  }
  return moves
}
