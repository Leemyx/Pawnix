import { Chess, DEFAULT_POSITION, type Color, type Move, type PieceSymbol, type Square } from 'chess.js'

export const maxPGNBytes = 4 * 1024 * 1024
export const chessResults = ['*', '1-0', '0-1', '1/2-1/2'] as const
export type ChessResult = (typeof chessResults)[number]
export type Promotion = Extract<PieceSymbol, 'q' | 'r' | 'b' | 'n'>
export const promotions: Promotion[] = ['q', 'r', 'b', 'n']

export type Study = {
  initialFen: string
  moves: Move[]
  headers: Record<string, string>
  result: ChessResult
  originalPGN?: string
}

export function newStudy(initialFen = DEFAULT_POSITION): Study {
  return { initialFen, moves: [], headers: {}, result: '*' }
}

export function replaySAN(fen: string, firstMove: string, line: readonly string[]) {
  if (!line.length) return
  try {
    const position = new Chess(fen)
    const moves = line.map((san) => position.move(san, { strict: true }))
    if (moves[0].lan === firstMove) return moves
  } catch {
    // Saved evidence may contain a line that the current rules cannot replay.
  }
}

export function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : typeof error === 'string' ? error : 'The operation failed.'
}

export function validatePosition(input: string) {
  const fields = input.trim().split(/\s+/)
  if (fields.length !== 6 || input.length > 512 || !fields.slice(4).every((field) => /^\d{1,7}$/.test(field))) {
    throw new Error('Enter a complete FEN with six fields and valid move counters.')
  }
  const chess = new Chess(fields.join(' '))
  const pieces = chess.board().flat()
  const previous = chess.turn() === 'w' ? 'b' : 'w'
  const king = pieces.find((piece) => piece?.type === 'k' && piece.color === previous)
  if (!king || chess.isAttacked(king.square, chess.turn())) {
    throw new Error('The side that just moved cannot be in check.')
  }
  for (const color of ['w', 'b'] as const) {
    const army = pieces.filter((piece) => piece?.color === color)
    if (army.length > 16 || army.filter((piece) => piece?.type === 'p').length > 8) {
      throw new Error('The position contains too many pieces or pawns for one side.')
    }
  }
  if (!/^(?:-|K?Q?k?q?)$/.test(fields[2])) throw new Error('Invalid FEN castling rights.')
  for (const right of fields[2]) {
    if (right === '-') break
    const color = right === right.toUpperCase() ? 'w' : 'b'
    const rank = color === 'w' ? '1' : '8'
    const file = right.toLowerCase() === 'k' ? 'h' : 'a'
    const castleKing = chess.get(('e' + rank) as Square)
    const rook = chess.get((file + rank) as Square)
    if (castleKing?.type !== 'k' || castleKing.color !== color || rook?.type !== 'r' || rook.color !== color) {
      throw new Error('FEN castling rights require the king and rook on their starting squares.')
    }
  }
  if (fields[3] !== '-') {
    const file = fields[3][0]
    const pawnSquare = (file + (previous === 'w' ? '4' : '5')) as Square
    const originSquare = (file + (previous === 'w' ? '2' : '7')) as Square
    const pawn = chess.get(pawnSquare)
    if (pawn?.type !== 'p' || pawn.color !== previous || chess.get(originSquare) ||
        chess.get(fields[3] as Square) || Number(fields[4]) !== 0) {
      throw new Error('The FEN en passant square must follow a two-square pawn move.')
    }
  }
  return chess.fen({ forceEnpassantSquare: true })
}

const isResult = (token: string): token is ChessResult => (chessResults as readonly string[]).includes(token)

// Frame each game for chess.js. Comments, tag strings, and nested variations
// may contain text that resembles a result or the start of another game.
function splitPGN(text: string) {
  const tokens = /\{[^}]*\}|;[^\n\r]*|^%[^\n\r]*|\[\s*\w+\s+"(?:\\.|[^"\\])*"\s*\]|[()*]|[^\s()[\]{};*]+|[^\s]/gm
  const games: { pgn: string; result?: ChessResult }[] = []
  let start = 0
  let depth = 0
  let movesStarted = false
  let tagsSeen = false
  let result: ChessResult | undefined

  for (const match of text.matchAll(tokens)) {
    const token = match[0]
    if ((token.startsWith('{') && token.endsWith('}')) || token.startsWith(';') || token.startsWith('%')) continue
    const tag = token.startsWith('[') && token.endsWith(']')
    if (depth === 0 && (result !== undefined || (tag && movesStarted))) {
      games.push({ pgn: text.slice(start, match.index).trim(), result })
      start = match.index
      result = undefined
      movesStarted = false
      tagsSeen = false
    }
    if (token === '(') depth++
    if (token === ')') depth--
    if (depth !== 0) continue
    if (tag) tagsSeen = true
    else if (isResult(token)) result = token
    else movesStarted = true
  }
  if (movesStarted || tagsSeen || result !== undefined) games.push({ pgn: text.slice(start).trim(), result })
  return games
}

export function importPGN(input: string): Study[] {
  if (new TextEncoder().encode(input).length > maxPGNBytes) throw new Error('PGN files can be up to 4 MiB.')
  const chunks = splitPGN(input.replace(/^\uFEFF/, '').trim())
  if (!chunks.length || chunks.length > 500) throw new Error('Provide a PGN with 1 to 500 games.')
  return chunks.map(({ pgn, result }, index) => {
    try {
      const chess = new Chess()
      chess.loadPgn(pgn)
      const headers = chess.getHeaders()
      const variant = Object.entries(headers).find(([key]) => key.toLowerCase() === 'variant')?.[1]
      if (variant && !/^(standard|chess|normal)$/i.test(variant)) throw new Error('Only standard chess is supported.')
      const taggedFEN = Object.entries(headers).find(([key]) => key.toLowerCase() === 'fen')?.[1]
      const initialFen = taggedFEN ? validatePosition(taggedFEN) : DEFAULT_POSITION
      const declared = pgn.match(/^\s*\[Result\s+"([^"]+)"\s*\]/mi)?.[1]
      if ((declared && !isResult(declared)) || (declared && result && declared !== result)) {
        throw new Error('The PGN result tag and movetext must agree.')
      }
      const moves = chess.history({ verbose: true })
      if (moves.length > 2048) throw new Error('A game can contain up to 2,048 half-moves.')
      if (!moves.length && !taggedFEN) throw new Error('There are no moves or starting position.')
      validateContinuation(initialFen, moves)
      const finalResult = result ?? (declared && isResult(declared) ? declared : '*')
      const study = { initialFen, moves, headers, result: finalResult, originalPGN: pgn }
      const end = positionStatus(study, moves.length)
      if (end.result && finalResult !== '*' && end.result !== finalResult) {
        throw new Error('The recorded result conflicts with the final board position.')
      }
      return study
    } catch (error) {
      throw new Error('Game ' + (index + 1) + ': ' + errorMessage(error))
    }
  })
}

function validateContinuation(initialFen: string, moves: Move[]) {
  const initial = new Chess(initialFen)
  let insufficient = initial.isInsufficientMaterial()
  const repetitions = new Map([[positionKey(initial.fen()), 1]])
  for (let index = 0; index < moves.length; index++) {
    const move = moves[index]
    if (insufficient || (repetitions.get(positionKey(move.before)) ?? 0) >= 5 || Number(move.before.split(' ')[4]) >= 150) {
      throw new Error('The movetext continues after an automatic draw.')
    }
    const key = positionKey(move.after)
    repetitions.set(key, (repetitions.get(key) ?? 0) + 1)
    if (move.captured || move.promotion) insufficient = new Chess(move.after).isInsufficientMaterial()
  }
}

export function positionAt(study: Study, ply: number) {
  return ply === 0 ? study.initialFen : study.moves[ply - 1].after
}

function positionKey(fen: string) {
  return fen.split(' ').slice(0, 4).join(' ')
}

export type PositionStatus = {
  text: string
  result?: ChessResult
  claimable?: string
}

export function positionStatus(study: Study, ply: number, chess = new Chess(positionAt(study, ply))): PositionStatus {
  const side = chess.turn() === 'w' ? 'White' : 'Black'
  if (chess.isCheckmate()) {
    return chess.turn() === 'w'
      ? { text: 'Checkmate · Black wins', result: '0-1' }
      : { text: 'Checkmate · White wins', result: '1-0' }
  }
  if (chess.isStalemate()) return { text: 'Draw · Stalemate', result: '1/2-1/2' }
  if (chess.isInsufficientMaterial()) return { text: 'Draw · Insufficient material', result: '1/2-1/2' }
  const fen = chess.fen()
  const halfmoves = Number(fen.split(' ')[4])
  const key = positionKey(fen)
  let repetitions = Number(positionKey(new Chess(study.initialFen).fen()) === key)
  for (let index = 0; index < ply; index++) {
    if (positionKey(study.moves[index].after) === key) repetitions++
  }
  if (repetitions >= 5) return { text: 'Draw · Fivefold repetition', result: '1/2-1/2' }
  if (halfmoves >= 150) return { text: 'Draw · 75-move rule', result: '1/2-1/2' }
  return {
    text: side + (chess.inCheck() ? ' to move · In check' : ' to move'),
    claimable: repetitions >= 3 ? 'threefold repetition' : halfmoves >= 100 ? 'the 50-move rule' : undefined,
  }
}

export function playMove(study: Study, ply: number, from: Square, to: Square, promotion?: Promotion) {
  const chess = new Chess(positionAt(study, ply))
  if (positionStatus(study, ply, chess).result) throw new Error('This position has ended.')
  const legal = chess.moves({ square: from, verbose: true }).find((move) => move.to === to && move.promotion === promotion)
  if (!legal) throw new Error('Illegal move.')
  const moves = [...study.moves.slice(0, ply), legal]
  const next: Study = { ...study, moves, result: '*', originalPGN: undefined }
  next.result = positionStatus(next, moves.length).result ?? '*'
  return next
}

const sanitizedHeader = (value: string) => value.replace(/["\\\r\n]/g, ' ')

export function exportPGN(study: Study) {
  if (study.originalPGN) return study.originalPGN
  const chess = new Chess(study.initialFen)
  for (const [name, value] of Object.entries(study.headers)) {
    if (/^[A-Za-z][A-Za-z0-9_]*$/.test(name) && !/^(result|fen|setup|plycount|termination)$/i.test(name)) {
      chess.setHeader(name, sanitizedHeader(value))
    }
  }
  chess.setHeader('Result', study.result)
  for (const move of study.moves) chess.move({ from: move.from, to: move.to, promotion: move.promotion })
  return chess.pgn({ maxWidth: 80 }).replace(/\n\n(\d+)\.\s+\.\.\. /, '\n\n$1... ')
}

export function gameRecord(study: Study) {
  const tag = (name: string, fallback = '?') => {
    const value = study.headers[name] ?? ''
    return (study.originalPGN ? value : sanitizedHeader(value)).trim() || fallback
  }
  return {
    pgn: exportPGN(study),
    initialFen: new Chess(study.initialFen).fen(),
    moves: study.moves.map((move) => move.lan),
    white: tag('White'),
    black: tag('Black'),
    event: tag('Event'),
    site: tag('Site'),
    round: tag('Round'),
    playedOn: tag('Date', '????.??.??'),
    result: study.result,
  }
}

export const pieceNames: Record<PieceSymbol, string> = { p: 'pawn', n: 'knight', b: 'bishop', r: 'rook', q: 'queen', k: 'king' }
export const colorName = (color: Color) => color === 'w' ? 'White' : 'Black'
