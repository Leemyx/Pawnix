import { Chess, type Color } from 'chess.js'

type Line = { id: string; name: string; san: string[]; anchor: number; level: number; idea: string }

export const openingLines: Line[] = [
  { id: 'italian', name: 'Italian Game', san: 'e4 e5 Nf3 Nc6 Bc4 Bc5 c3 Nf6 d3 d6 O-O O-O'.split(' '), anchor: 5, level: 1,
    idea: 'The bishop eyes f7 while the other pieces develop. With c3 and d3, White can prepare d4 without rushing. Both sides can castle before opening the center.' },
  { id: 'ruy', name: 'Ruy Lopez', san: 'e4 e5 Nf3 Nc6 Bb5 a6 Ba4 Nf6 O-O Be7 Re1 b5 Bb3 d6'.split(' '), anchor: 5, level: 2,
    idea: 'Bb5 pressures the knight that defends e5. White builds toward c3 and d4. Black gains queenside space and supports e5 before completing development.' },
  { id: 'scotch', name: 'Scotch Game', san: 'e4 e5 Nf3 Nc6 d4 exd4 Nxd4 Nf6 Nc3 Bb4'.split(' '), anchor: 5, level: 1,
    idea: 'White opens the center early and develops behind the d4 knight. Black attacks e4 and can pin the c3 knight to increase the pressure.' },
  { id: 'sicilian', name: 'Sicilian Defense', san: 'e4 c5 Nf3 d6 d4 cxd4 Nxd4 Nf6 Nc3'.split(' '), anchor: 2, level: 2,
    idea: 'Trading the c-pawn for White’s d-pawn gives Black a half-open c-file and a central pawn majority. White develops quickly and uses the space from e4.' },
  { id: 'najdorf', name: 'Sicilian Defense · Najdorf', san: 'e4 c5 Nf3 d6 d4 cxd4 Nxd4 Nf6 Nc3 a6 Be3 e5 Nb3 Be6'.split(' '), anchor: 10, level: 3,
    idea: 'Black’s a6 prevents a piece from using b5 and prepares queenside expansion. After e5, White retreats the knight and can try to exploit d5.' },
  { id: 'french', name: 'French Defense', san: 'e4 e6 d4 d5 e5 c5 c3 Nc6 Nf3 Qb6'.split(' '), anchor: 2, level: 2,
    idea: 'The pawn chains point to opposite wings. Black challenges White’s chain at d4 with c5. White supports d4 and develops before pushing on the kingside.' },
  { id: 'caro', name: 'Caro-Kann Defense', san: 'e4 c6 d4 d5 Nc3 dxe4 Nxe4 Bf5 Ng3 Bg6'.split(' '), anchor: 2, level: 1,
    idea: 'Black prepares d5 and develops the light-squared bishop before playing e6. White can gain a tempo against the bishop while developing.' },
  { id: 'scandi', name: 'Scandinavian Defense', san: 'e4 d5 exd5 Qxd5 Nc3 Qa5 d4 Nf6'.split(' '), anchor: 2, level: 1,
    idea: 'Black challenges e4 immediately. White gains time against the queen with Nc3 and can claim the center with d4.' },
  { id: 'qg', name: 'Queen’s Gambit Declined', san: 'd4 d5 c4 e6 Nc3 Nf6 Bg5 Be7 e3 O-O'.split(' '), anchor: 4, level: 1,
    idea: 'White’s c-pawn challenges d5. Black supports d5 and castles. Before freeing the c8 bishop, Black often prepares a central break with c5 or e5.' },
  { id: 'slav', name: 'Slav Defense', san: 'd4 d5 c4 c6 Nf3 Nf6 Nc3 dxc4 a4 Bf5'.split(' '), anchor: 4, level: 2,
    idea: 'Black supports d5 with c6 and keeps the c8 bishop free. After Black captures on c4, a4 makes it harder to hold the pawn with b5.' },
  { id: 'kid', name: 'King’s Indian Defense', san: 'd4 Nf6 c4 g6 Nc3 Bg7 e4 d6 Nf3 O-O Be2 e5'.split(' '), anchor: 6, level: 3,
    idea: 'Black lets White build a broad center, then attacks it with e5 or c5. White can use the extra space, especially on the queenside if the center closes.' },
  { id: 'english', name: 'English Opening', san: 'c4 e5 Nc3 Nf6 g3 d5 cxd5 Nxd5 Bg2'.split(' '), anchor: 1, level: 2,
    idea: 'White controls d5 from the flank and puts the bishop on the long diagonal. Black uses e5 and d5 to establish a central presence.' },
  { id: 'london', name: 'London System', san: 'd4 d5 Nf3 Nf6 Bf4 e6 e3 c5 c3 Nc6'.split(' '), anchor: 5, level: 1,
    idea: 'White develops the bishop before closing the pawn chain with e3 and c3. Black can challenge the center with c5 before White finishes development.' },
  { id: 'pirc', name: 'Pirc Defense', san: 'e4 d6 d4 Nf6 Nc3 g6 Nf3 Bg7 Be2 O-O'.split(' '), anchor: 6, level: 2,
    idea: 'Develop the bishop on the long diagonal and castle. White has space in the center, which Black can challenge after development.' },
  { id: 'alekhine', name: 'Alekhine Defense', san: 'e4 Nf6 e5 Nd5 d4 d6 Nf3 Bg4 Be2 e6'.split(' '), anchor: 2, level: 2,
    idea: 'Invite the e-pawn forward, then challenge it with d6. The bishop develops before Black plays e6.' },
  { id: 'dragon', name: 'Sicilian Defense · Dragon', san: 'e4 c5 Nf3 d6 d4 cxd4 Nxd4 Nf6 Nc3 g6 Be3 Bg7 f3 O-O'.split(' '), anchor: 10, level: 3,
    idea: 'The bishop takes the long diagonal from g7. Castle promptly and watch White’s plans on the kingside.' },
  { id: 'nimzo', name: 'Nimzo-Indian Defense', san: 'd4 Nf6 c4 e6 Nc3 Bb4 e3 O-O Bd3 d5'.split(' '), anchor: 6, level: 2,
    idea: 'The bishop pins White’s knight to the king. Black can castle and challenge the center with d5.' },
  { id: 'dutch', name: 'Dutch Defense', san: 'd4 f5 g3 Nf6 Bg2 e6 Nf3 Be7 O-O O-O'.split(' '), anchor: 2, level: 2,
    idea: 'The f-pawn contests e4. Develop the kingside pieces and castle before expanding further.' },
  { id: 'grunfeld', name: 'Grünfeld Defense', san: 'd4 Nf6 c4 g6 Nc3 d5 cxd5 Nxd5 e4 Nxc3 bxc3 Bg7'.split(' '), anchor: 6, level: 3,
    idea: 'White builds a large pawn center. Black’s bishop and a later c5 can put pressure on d4.' },
  { id: 'vienna', name: 'Vienna Game', san: 'e4 e5 Nc3 Nf6 Bc4 Nc6 d3 Bc5 Nf3'.split(' '), anchor: 3, level: 1,
    idea: 'Develop both knights and the bishop. The d-pawn supports the center while the kingside pieces prepare to castle.' },
  { id: 'evans', name: 'Italian Game · Evans Gambit', san: 'e4 e5 Nf3 Nc6 Bc4 Bc5 b4 Bxb4 c3 Ba5 d4 exd4 O-O'.split(' '), anchor: 7, level: 2,
    idea: 'White offers the b-pawn to gain time against the bishop and build a center with c3 and d4.' },
  { id: 'catalan', name: 'Catalan Opening', san: 'd4 Nf6 c4 e6 g3 d5 Bg2 Be7 Nf3 O-O O-O'.split(' '), anchor: 7, level: 3,
    idea: 'White’s bishop watches the long diagonal from g2. Develop and castle before pressing against the center.' },
  { id: 'reti', name: 'Réti Opening', san: 'Nf3 d5 c4 e6 g3 Nf6 Bg2 Be7 O-O O-O'.split(' '), anchor: 3, level: 2,
    idea: 'Use the knight and c-pawn to challenge the center, then develop the bishop along the long diagonal.' },
  { id: 'petrov', name: 'Petrov Defense', san: 'e4 e5 Nf3 Nf6 Nxe5 d6 Nf3 Nxe4 d4 d5 Bd3 Be7 O-O O-O'.split(' '), anchor: 4, level: 1,
    idea: 'Black develops a knight and attacks e4. After the center pawns are exchanged, both sides can develop a bishop and castle.' },
  { id: 'philidor', name: 'Philidor Defense', san: 'e4 e5 Nf3 d6 d4 Nf6 Nc3 Nbd7 Bc4 Be7 O-O O-O'.split(' '), anchor: 4, level: 1,
    idea: 'Black supports e5 with the d-pawn, then develops both knights and castles. White can use d4 to claim space.' },
  { id: 'bishops-opening', name: 'Bishop’s Opening', san: 'e4 e5 Bc4 Nf6 d3 Nc6 Nf3 Bc5 O-O O-O'.split(' '), anchor: 3, level: 1,
    idea: 'White develops the bishop early and aims it at f7. Support e4 with d3, bring out the knight and castle.' },
  { id: 'four-knights', name: 'Four Knights Game · Spanish Variation', san: 'e4 e5 Nf3 Nc6 Nc3 Nf6 Bb5 Bb4 O-O O-O d3 d6'.split(' '), anchor: 7, level: 1,
    idea: 'Both sides develop two knights and castle. White’s bishop puts pressure on the knight that guards e5.' },
  { id: 'two-knights-defense', name: 'Italian Game · Two Knights Defense', san: 'e4 e5 Nf3 Nc6 Bc4 Nf6 d3 Bc5 O-O O-O'.split(' '), anchor: 6, level: 2,
    idea: 'Black develops a knight and attacks e4. White can protect that pawn with d3, then both sides can castle.' },
  { id: 'qga', name: 'Queen’s Gambit Accepted', san: 'd4 d5 c4 dxc4 Nf3 Nf6 e3 e6 Bxc4 c5 O-O a6'.split(' '), anchor: 4, level: 1,
    idea: 'Black takes the c-pawn and develops. After White recovers it with the bishop, Black can challenge d4 with c5.' },
  { id: 'tarrasch', name: 'Queen’s Gambit Declined · Tarrasch Defense', san: 'd4 d5 c4 e6 Nc3 c5 cxd5 exd5 Nf3 Nc6 g3 Nf6 Bg2 Be7'.split(' '), anchor: 6, level: 2,
    idea: 'Black challenges d4 early with c5. After the exchange, develop around the isolated d-pawn and use the open lines for active pieces.' },
  { id: 'modern-benoni', name: 'Modern Benoni', san: 'd4 Nf6 c4 c5 d5 e6 Nc3 exd5 cxd5 d6 e4 g6 Nf3 Bg7'.split(' '), anchor: 8, level: 3,
    idea: 'White gains central space with d5. Black develops the bishop to g7 and can look for a queenside pawn break with b5.' },
  { id: 'english-symmetrical', name: 'English Opening · Symmetrical Variation', san: 'c4 c5 Nc3 Nc6 g3 g6 Bg2 Bg7 Nf3 Nf6 O-O O-O'.split(' '), anchor: 2, level: 1,
    idea: 'Black matches White’s first move. Both sides can develop the bishops on long diagonals and castle before deciding when to play a central pawn break.' },
  { id: 'nimzo-larsen', name: 'Nimzo–Larsen Attack', san: 'b3 e5 Bb2 Nc6 e3 d5 Bb5 Bd6 Nf3 Qe7 O-O'.split(' '), anchor: 3, level: 2,
    idea: 'White develops the bishop on b2 to pressure e5 from a distance. Bring out the other pieces and castle before challenging the center further.' },
  { id: 'bird', name: 'Bird’s Opening', san: 'f4 d5 Nf3 Nf6 e3 g6 Be2 Bg7 O-O O-O'.split(' '), anchor: 1, level: 2,
    idea: 'The f-pawn controls e5. Develop the knight and bishop and castle early, because moving the f-pawn also exposes your king.' },
  { id: 'sicilian-accelerated-dragon', name: 'Sicilian Defense · Accelerated Dragon', san: 'e4 c5 Nf3 Nc6 d4 cxd4 Nxd4 g6 c4 Bg7 Be3 Nf6 Nc3 O-O'.split(' '), anchor: 8, level: 3,
    idea: 'Black develops the bishop to g7 without first playing d6. White’s c4 pawn makes a quick d5 break harder for Black.' },
]

// The move at the anchor defines the opening and identifies its study side.
export function openingSide(line: Line): Color {
  return line.anchor % 2 === 0 ? 'b' : 'w'
}

export type OpeningGame = { id: number; side: string; result: string; moves: string[] }
export const positionKey = (fen: string) => fen.split(' ').slice(0, 4).join(' ')

export function openingPositions(sequence: string[]) {
  const board = new Chess()
  const positions = [board.fen()]
  const moves = sequence.map((move) => {
    const played = board.move(move)
    positions.push(board.fen())
    return played
  })
  return { moves, positions }
}

const catalog = openingLines.map((line) => ({ ...line, ...openingPositions(line.san) }))

function matchLine(positions: string[], line: typeof catalog[number]) {
  const keys = positions.map(positionKey)
  for (let ply = 1; ply < keys.length; ply++) {
    const bookPly = line.positions.findIndex((fen, index) => index >= line.anchor && positionKey(fen) === keys[ply])
    if (bookPly >= 0) return { ply, bookPly }
  }
}

export function identifyOpening(moves: string[]) {
  const { positions } = openingPositions(moves)
  let detected: { id: string; ply: number; depth: number } | undefined
  for (const line of catalog) {
    const match = matchLine(positions, line)
    if (match && (!detected || line.anchor > detected.depth)) detected = { id: line.id, ply: match.ply, depth: line.anchor }
  }
  return detected
}

export function repertoireDeviation(game: OpeningGame, lineID: string) {
  const line = catalog.find(({ id }) => id === lineID)
  if (!line) return undefined
  const { positions, moves } = openingPositions(game.moves)
  const match = matchLine(positions, line)
  if (!match) return undefined
  for (let index = match.ply; index < moves.length; index++) {
    const expected = line.moves[index - match.ply + match.bookPly]
    if (!expected) return undefined
    if (expected.lan !== moves[index].lan) {
      return moves[index].color === game.side
        ? { ply: index, expected: expected.san, actual: moves[index].san, move: moves[index].lan, fen: positions[index] }
        : undefined
    }
  }
}

export function summarizeOpenings(games: OpeningGame[], side: Color) {
  const summary = new Map<string, { wins: number; draws: number; losses: number; games: { game: OpeningGame; ply: number }[] }>()
  for (const game of games) {
    if (game.side !== side) continue
    const detected = identifyOpening(game.moves)
    const id = detected?.id ?? ''
    const row = summary.get(id) ?? { wins: 0, draws: 0, losses: 0, games: [] }
    if (game.result === '1/2-1/2') row.draws++
    else if (game.result === (side === 'w' ? '1-0' : '0-1')) row.wins++
    else row.losses++
    row.games.push({ game, ply: detected?.ply ?? 0 })
    summary.set(id, row)
  }
  return summary
}

export function recommendOpening(side: Color, level: number, summary: ReturnType<typeof summarizeOpenings>) {
  const preferred = side === 'w' ? ['italian', 'ruy', 'catalan'] : ['caro', 'sicilian', 'najdorf']
  const eligible = openingLines.filter((line) => openingSide(line) === side && line.level <= level)
  const familiar = eligible.filter((line) => summary.has(line.id))
  familiar.sort((a, b) => {
    const first = summary.get(a.id)!
    const second = summary.get(b.id)!
    return second.losses - first.losses || second.games.length - first.games.length
  })
  return familiar[0] ?? eligible.find((line) => line.id === preferred[level - 1]) ?? eligible[0]
}

export function openingPracticePly(moves: ReturnType<typeof openingPositions>['moves'], start: number, side: Color) {
  let ply = start
  while (ply < moves.length && moves[ply].color !== side) ply++
  return ply
}
