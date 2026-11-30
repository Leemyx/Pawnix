import assert from 'node:assert/strict'
import { test } from 'node:test'
import { Chess, SQUARES } from 'chess.js'
import { arrowGeometry } from '../src/chess/arrowGeometry.ts'
import { describeTeachingMove } from '../src/chess/teachingMove.ts'
import { defaultPreferences, parsePreferences } from '../src/preferences.ts'

test('teaching is enabled by default and the preference can persist off', () => {
  assert.equal(defaultPreferences.visualTeaching, true)
  assert.equal(parsePreferences('{"workspace":"light"}').visualTeaching, true)
  assert.equal(parsePreferences('{"visualTeaching":false}').visualTeaching, false)
  assert.equal(parsePreferences('{"visualTeaching":"false"}').visualTeaching, true)
})

test('teaching leads with the piece and colors while keeping notation separate', () => {
  const board = new Chess()
  const cue = describeTeachingMove(board.move('e4'))
  assert.equal(cue.instruction, 'Move the white pawn from yellow to green.')
  assert.match(cue.explanation, /center of the board/)
  assert.equal(cue.san, 'e4')
  assert.match(describeTeachingMove(board.move('Nf6')).explanation, /jumps in an L shape/)
})

test('capture and en passant cues agree with the legal reply', () => {
  const board = new Chess()
  for (const san of ['e4', 'd5']) board.move(san)
  assert.equal(describeTeachingMove(board.move('exd5')).instruction, 'Take the black pawn on green with the white pawn on yellow.')
  const ep = describeTeachingMove(new Chess('7k/8/8/3pP3/8/8/8/K7 w - d6 0 2').move('exd6'))
  assert.equal(ep.instruction, 'Move the white pawn from yellow to green.')
  assert.match(ep.explanation, /green square is empty.*black pawn/)
})

test('castling and underpromotion describe the extra action', () => {
  const game = new Chess('r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 17')
  const black = game.move('O-O')
  assert.deepEqual([black.from, black.to], ['e8', 'g8'])
  assert.match(describeTeachingMove(black).explanation, /rook moves next to it automatically/)
  const white = game.move('O-O-O')
  assert.deepEqual([white.from, white.to], ['e1', 'c1'])
  assert.match(describeTeachingMove(white).instruction, /white king/)
  const promotion = describeTeachingMove(new Chess('7k/P7/8/8/8/8/8/K7 w - - 0 1').move('a8=R+'))
  assert.match(promotion.explanation, /choose a rook.*puts it in check/)
  assert.match(describeTeachingMove(new Chess('8/8/8/8/8/5kq1/8/7K b - - 0 1').move('Qg2#')).explanation, /checkmate/)
})

test('teaching arrow rotates with the board and its knight bend ends in the destination', () => {
  const knight = { from: 'g1', to: 'f3', knight: true }
  const white = arrowGeometry(SQUARES, knight)
  const black = arrowGeometry([...SQUARES].reverse(), knight)
  assert.deepEqual(white.corner, [6.5, 5.5])
  assert.deepEqual(black.corner, [1.5, 2.5])
  assert.deepEqual(white.head[0], [5.38, 5.5])
  assert.deepEqual(black.head[0], [2.62, 2.5])
  const sideways = arrowGeometry(SQUARES, { from: 'b1', to: 'd2', knight: true })
  assert.deepEqual(sideways.corner, [3.5, 7.5])
  assert.deepEqual(sideways.head[0], [3.5, 6.38])
  const straight = arrowGeometry(SQUARES, { from: 'e1', to: 'g1' })
  assert.equal(straight.corner, undefined)
  assert.deepEqual(straight.head[0], [6.62, 7.5])
  assert.equal(arrowGeometry(SQUARES, { from: 'e1', to: 'e1' }), undefined)
})
