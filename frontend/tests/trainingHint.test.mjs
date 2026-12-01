import assert from 'node:assert/strict'
import test from 'node:test'
import { Chess } from 'chess.js'
import { firstTrainingHint } from '../src/chess/trainingHint.ts'

test('first hints prioritize escaping check and verified legal captures after the original move', () => {
  const check = new Chess('4r2k/8/8/8/8/8/8/4K3 w - - 0 1')
  assert.match(firstTrainingHint(check.fen(), 'Kf1', check.moves({ verbose: true })[0]), /king is under attack/)

  const position = new Chess('7k/8/8/8/2p5/8/3P4/K7 w - - 0 1')
  const solution = position.moves({ verbose: true }).find((move) => move.lan === 'a1b1')
  assert.match(firstTrainingHint(position.fen(), 'd4', solution), /could capture the piece/)
  assert.doesNotMatch(firstTrainingHint(position.fen(), 'Kb1', solution), /could capture the piece/)
  assert.doesNotMatch(firstTrainingHint(position.fen(), 'unknown', solution), /could capture the piece/)
})

test('first hints can point to a tactical goal without naming the moving piece or square', () => {
  const position = new Chess('8/8/8/8/8/5kq1/8/7K b - - 0 1')
  const mate = position.moves({ verbose: true }).find((move) => move.lan === 'g3g2')
  const text = firstTrainingHint(position.fen(), '', mate)
  assert.match(text, /attacks the opposing king/)
  assert.doesNotMatch(text, /queen|g3|g2/)
})
