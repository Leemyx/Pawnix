import assert from 'node:assert/strict'
import { test } from 'node:test'
import { Chess, SQUARES } from 'chess.js'
import { arrowGeometry } from '../src/chess/arrowGeometry.ts'
import { describeTeachingMove } from '../src/chess/teachingMove.ts'

test('localizes special-move instructions and preserves SAN', () => {
  const promotion = new Chess('7k/P7/8/8/8/8/8/K7 w - - 0 1').move('a8=R+')
  const romanian = describeTeachingMove(promotion, 'ro')
  assert.match(romanian.instruction, /pătratul galben/)
  assert.match(romanian.explanation, /promovare \(turn\)/)
  assert.equal(romanian.san, 'a8=R+')

  const capture = new Chess('7k/8/8/3pP3/8/8/8/K7 w - d6 0 2').move('exd6')
  const russian = describeTeachingMove(capture, 'ru')
  assert.match(russian.explanation, /Зелёная клетка пуста/)
  assert.equal(russian.san, 'exd6')
})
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

test('the shared arrow rotates with the board and rounds its knight bend', () => {
  const knight = { from: 'g1', to: 'f3' }
  const white = arrowGeometry(SQUARES, knight)
  const black = arrowGeometry([...SQUARES].reverse(), knight)
  assert.match(white.shaft, /Q 6.5 5.5 /)
  assert.match(black.shaft, /Q 1.5 2.5 /)
  assert.deepEqual(white.head[0], [5.6, 5.5])
  assert.deepEqual(black.head[0], [2.4, 2.5])
  const sideways = arrowGeometry(SQUARES, { from: 'b1', to: 'd2' })
  assert.match(sideways.shaft, /Q 3.5 7.5 /)
  assert.deepEqual(sideways.head[0], [3.5, 6.6])
  assert.equal(arrowGeometry(SQUARES, { from: 'e1', to: 'e1' }), undefined)
})

test('short and long straight arrows share a proportioned triangular head', () => {
  for (const move of [{ from: 'e1', to: 'f1' }, { from: 'b7', to: 'g2' }]) {
    const { shaft, head: [tip, left, right] } = arrowGeometry(SQUARES, move)
    assert.match(shaft, /^M [0-9.]+ [0-9.]+ L [0-9.]+ [0-9.]+$/)
    const base = [(left[0] + right[0]) / 2, (left[1] + right[1]) / 2]
    assert.ok(Math.abs(Math.hypot(tip[0] - base[0], tip[1] - base[1]) - .40) < 1e-9)
    assert.ok(Math.abs(Math.hypot(left[0] - right[0], left[1] - right[1]) - .46) < 1e-9)
  }
})
