import assert from 'node:assert/strict'
import { test } from 'node:test'
import { Chess } from 'chess.js'
import { boardIndicatorPosition, consumeClassificationAnimation, expectedPointsRole } from '../src/chess/classificationPresentation.ts'
import { parsePreferences } from '../src/preferences.ts'

test('preserved wins identify the grading evidence without relabelling older reviews', () => {
  assert.equal(expectedPointsRole({ MissedMate: 1, GradingModel: 'win-percent' }), 'Grading basis · Missed mate')
  assert.equal(expectedPointsRole({ GradingModel: 'stockfish-wdl' }), 'Experimental grading')
  assert.equal(expectedPointsRole({}), 'Diagnostic')
})

test('destination badge follows both orientations, including underpromotion', () => {
  const board = new Chess('7k/P7/8/8/8/8/8/6K1 w - - 0 1')
  const played = board.move({ from: 'a7', to: 'a8', promotion: 'n' })
  const squares = board.board().flatMap((rank, index) =>
    rank.map((_, file) => 'abcdefgh'[file] + (8 - index)))
  assert.deepEqual(boardIndicatorPosition(squares, played.to), { gridColumn: 1, gridRow: 1 })
  assert.deepEqual(boardIndicatorPosition(squares.reverse(), played.to), { gridColumn: 8, gridRow: 8 })
})

test('classifications animate once and respect playback preferences', () => {
  const first = {}
  assert.equal(consumeClassificationAnimation(first, 'full', false), 'classification-full')
  assert.equal(consumeClassificationAnimation(first, 'full', false), undefined)
  const next = {}
  assert.equal(consumeClassificationAnimation(next, 'minimal', false), 'classification-minimal')
  const reduced = {}
  assert.equal(consumeClassificationAnimation(reduced, 'full', true), undefined)
  assert.equal(consumeClassificationAnimation(reduced, 'full', false), undefined)
  assert.equal(consumeClassificationAnimation({}, 'off', false), undefined)
  for (const mode of ['off', 'minimal', 'full']) {
    assert.equal(parsePreferences(JSON.stringify({ classificationAnimationMode: mode })).classificationAnimationMode, mode)
  }
})
