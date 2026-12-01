import assert from 'node:assert/strict'
import test from 'node:test'
import { Chess } from 'chess.js'
import { forkExercises, backRankExercises } from '../src/chess/tacticalExercises.ts'

test('the knight fork attacks the queen after every legal reply to check', () => {
  const [exercise] = forkExercises
  const chess = new Chess(exercise.fen)
  assert.equal(chess.isCheck(), false)
  const fork = chess.move({ from: 'c3', to: exercise.target })
  assert.equal(fork.san, 'Nb5+')
  assert.ok(chess.moves().length > 0)
  for (const reply of chess.moves()) {
    chess.move(reply)
    assert.ok(chess.moves({ verbose: true }).some((move) => move.lan === 'b5d6' && move.captured === 'q'))
    chess.undo()
  }
})

test('the back-rank exercise ends in legal mate from a non-terminal position', () => {
  const [exercise] = backRankExercises
  const chess = new Chess(exercise.fen)
  assert.equal(chess.isGameOver(), false)
  assert.equal(chess.move({ from: 'e1', to: exercise.target }).san, 'Re8#')
  assert.equal(chess.isCheckmate(), true)
})
