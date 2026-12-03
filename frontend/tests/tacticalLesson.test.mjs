import assert from 'node:assert/strict'
import test from 'node:test'
import { Chess } from 'chess.js'
import { forkExercises, backRankExercises, pinExercises, skewerExercises } from '../src/chess/tacticalExercises.ts'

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

test('the bishop move pins the knight to the king without giving check', () => {
  const [exercise] = pinExercises
  const chess = new Chess(exercise.fen)
  assert.equal(chess.isGameOver(), false)
  assert.equal(chess.move({ from: 'b2', to: exercise.target }).san, 'Ba3')
  assert.equal(chess.isCheck(), false)
  assert.equal(chess.isAttacked(exercise.resultArrow.to, 'w'), true)
  assert.equal(chess.get(exercise.resultArrow.to)?.type, 'n')
  assert.equal(chess.get('f8')?.type, 'k')
  assert.deepEqual(chess.moves({ square: 'e7' }), [])
  assert.ok(chess.moves({ square: 'f8' }).length > 0)
  chess.undo()
  chess.move('Bc3')
  assert.ok(chess.moves({ square: 'e7' }).length > 0)
})

test('the skewer allows the rook to capture the queen after every legal king reply', () => {
  const [exercise] = skewerExercises
  const chess = new Chess(exercise.fen)
  assert.equal(chess.isGameOver(), false)
  assert.equal(chess.move({ from: 'a1', to: exercise.target }).san, 'Re1+')
  const replies = chess.moves({ verbose: true })
  assert.ok(replies.length > 0)
  for (const reply of replies) {
    assert.equal(reply.piece, 'k')
    chess.move(reply.san)
    assert.equal(chess.move({ from: 'e1', to: 'e7' }).captured, 'q')
    chess.undo()
    chess.undo()
  }
})
