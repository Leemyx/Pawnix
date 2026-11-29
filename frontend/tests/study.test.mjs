import assert from 'node:assert/strict'
import { test } from 'node:test'
import { Chess, DEFAULT_POSITION } from 'chess.js'
import { exportPGN, gameRecord, importPGN, newStudy, playMove, positionAt, positionStatus, validatePosition } from '../src/chess/study.ts'

function play(study, moves) {
  for (const [from, to, promotion] of moves) study = playMove(study, study.moves.length, from, to, promotion)
  return study
}

test('legal moves, coordinates, historical positions and branching', () => {
  assert.throws(() => playMove(newStudy(), 0, 'e2', 'e5'), /Illegal move/)
  const study = play(newStudy(), [['e2', 'e4'], ['e7', 'e5'], ['g1', 'f3']])
  assert.deepEqual(study.moves.map((move) => move.san), ['e4', 'e5', 'Nf3'])
  assert.equal(positionAt(study, 0), DEFAULT_POSITION)
  assert.equal(new Chess(positionAt(study, 1)).get('e4').type, 'p')
  const branch = playMove(study, 1, 'c7', 'c5')
  assert.deepEqual(branch.moves.map((move) => move.san), ['e4', 'c5'])
  assert.equal(study.moves.length, 3)
})

test('castling both sides and castling through check', () => {
  const initial = 'r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1'
  const game = play(newStudy(validatePosition(initial)), [['e1', 'g1'], ['e8', 'c8']])
  assert.deepEqual(game.moves.map((move) => move.san), ['O-O', 'O-O-O'])
  const final = new Chess(positionAt(game, 2))
  assert.equal(final.get('f1').type, 'r')
  assert.equal(final.get('d8').type, 'r')
  const attacked = newStudy(validatePosition('r3kr1r/8/8/8/8/8/8/R3K2R w KQkq - 0 1'))
  assert.throws(() => playMove(attacked, 0, 'e1', 'g1'), /Illegal move/)
})

test('en passant and a pinned en passant pawn', () => {
  const study = play(newStudy(), [['e2', 'e4'], ['a7', 'a6'], ['e4', 'e5'], ['d7', 'd5'], ['e5', 'd6']])
  assert.equal(study.moves.at(-1).san, 'exd6')
  assert.equal(new Chess(positionAt(study, 5)).get('d5'), undefined)
  const pin = newStudy(validatePosition('k3r3/8/8/3pP3/8/8/8/4K3 w - d6 0 1'))
  assert.throws(() => playMove(pin, 0, 'e5', 'd6'), /Illegal move/)
})

test('promotion requires a valid piece and supports underpromotion', () => {
  const start = newStudy(validatePosition('7k/P7/8/8/8/8/8/7K w - - 0 1'))
  assert.throws(() => playMove(start, 0, 'a7', 'a8'), /Illegal move/)
  for (const piece of ['q', 'r', 'b', 'n']) {
    const game = playMove(start, 0, 'a7', 'a8', piece)
    assert.match(game.moves[0].san, new RegExp('=' + piece.toUpperCase()))
    assert.equal(new Chess(positionAt(game, 1)).get('a8').type, piece)
  }
})

test('checkmate, stalemate, insufficient material and move-count draws', () => {
  const mate = play(newStudy(), [['f2', 'f3'], ['e7', 'e5'], ['g2', 'g4'], ['d8', 'h4']])
  assert.equal(mate.moves.at(-1).san, 'Qh4#')
  assert.equal(mate.result, '0-1')
  assert.throws(() => playMove(mate, 4, 'b1', 'c3'), /ended/)
  const stalemate = newStudy(validatePosition('7k/5Q2/6K1/8/8/8/8/8 b - - 0 1'))
  const material = newStudy(validatePosition('7k/8/8/8/8/8/8/7K w - - 0 1'))
  const fifty = newStudy(validatePosition('7k/8/8/8/8/8/6R1/1K6 w - - 100 81'))
  const seventyFive = newStudy(validatePosition('7k/8/8/8/8/8/6R1/1K6 w - - 150 81'))
  assert.match(positionStatus(stalemate, 0).text, /Stalemate/)
  assert.match(positionStatus(material, 0).text, /material/)
  assert.equal(positionStatus(fifty, 0).claimable, 'the 50-move rule')
  assert.equal(positionStatus(seventyFive, 0).result, '1/2-1/2')
  const mateOnThreshold = newStudy(validatePosition('7k/6Q1/6K1/8/8/8/8/8 b - - 150 81'))
  assert.equal(positionStatus(mateOnThreshold, 0).result, '1-0')
})

test('threefold claim and automatic fivefold repetition', () => {
  const cycle = [['g1', 'f3'], ['g8', 'f6'], ['f3', 'g1'], ['f6', 'g8']]
  const threefold = play(newStudy(), [...cycle, ...cycle])
  assert.equal(positionStatus(threefold, 8).claimable, 'threefold repetition')
  assert.equal(threefold.result, '*')
  const fivefold = play(threefold, [...cycle, ...cycle])
  assert.equal(fivefold.result, '1/2-1/2')
  assert.equal(positionStatus(fivefold, 7).claimable, undefined)
  assert.throws(() => playMove(fivefold, 16, 'g1', 'f3'), /ended/)
})

test('multi-game PGN keeps tags, comments and variations and normalizes move identity', () => {
  const source = '[Event "Test"]\n[White "Alice"]\n[Black "Bob"]\n[Result "1-0"]\n\n1. e4 {result 0-1 [Event "text"]} e5 (1... c5 (1... e6)) 2. Nf3 1-0'
  const [first, second] = importPGN('\uFEFF' + source + '\r\n\r\n[Event "Second"]\n\n1. d4 d5 *')
  assert.equal(second.headers.Event, 'Second')
  assert.equal(first.result, '1-0')
  assert.equal(first.headers.White, 'Alice')
  assert.deepEqual(gameRecord(first).moves, ['e2e4', 'e7e5', 'g1f3'])
  assert.equal(exportPGN(first), source)
  assert.equal(importPGN('1. e4 *\n\n1. d4 *').length, 2)
  const edited = playMove(first, 1, 'c7', 'c5')
  assert.deepEqual(importPGN(exportPGN(edited))[0].moves.map((move) => move.san), ['e4', 'c5'])
  assert.equal(gameRecord(edited).result, '*')
})

test('FEN and PGN round-trip a custom starting position with Black to move', () => {
  const fen = '7k/7p/8/8/8/8/P7/1K6 b - - 0 17'
  const game = play(newStudy(validatePosition(fen)), [['h7', 'h5'], ['a2', 'a4']])
  const pgn = exportPGN(game)
  assert.match(pgn, /17\.{3} h5/)
  const again = importPGN(pgn)[0]
  assert.equal(again.initialFen, fen)
  assert.equal(positionAt(again, 2), positionAt(game, 2))
  assert.equal(importPGN(exportPGN(newStudy(fen)))[0].initialFen, fen)
  assert.deepEqual(gameRecord(again), gameRecord(game))
})

test('invalid notation and games continuing after automatic draws are rejected', () => {
  for (const fen of [
    'not FEN',
    '8/8/8/8/8/8/4k3/4K3 w - - 0 1',
    '7k/8/8/8/8/8/8/4K3 w K - 0 1',
    '7k/8/8/8/8/8/8/4K3 w - e6 0 1',
  ]) assert.throws(() => validatePosition(fen))
  assert.throws(() => importPGN('1. e5 *'), /Game 1.*Invalid move/)
  assert.throws(() => importPGN('1. e4 e5 *\n\n1. Qa8 *'), /Game 2.*Invalid move/)
  assert.throws(() => importPGN('[Result "0-1"]\n\n1. e4 1-0'), /must agree/)
  assert.throws(() => importPGN('[SetUp "1"]\n[FEN "7k/8/8/8/8/8/8/7K w - - 0 1"]\n\n1. Kg2 *'), /automatic draw/)
})
