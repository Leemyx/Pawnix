import assert from 'node:assert/strict'
import test from 'node:test'
import { Chess } from 'chess.js'
import { castlingExercises, promotionExercises, enPassantExercises } from '../src/chess/specialMoveExercises.ts'

test('castling lessons legally move both the king and the rook on either side', () => {
  assert.equal(castlingExercises.length, 2)
  for (const [index, exercise] of castlingExercises.entries()) {
    const chess = new Chess(exercise.fen)
    const move = chess.move({ from: 'e1', to: exercise.target })
    assert.equal(index === 0 ? move.isKingsideCastle() : move.isQueensideCastle(), true)
    assert.equal(chess.get(index === 0 ? 'f1' : 'd1')?.type, 'r')
  }
})

test('the promotion exercise accepts all four legal pieces', () => {
  const [exercise] = promotionExercises
  const chess = new Chess(exercise.fen)
  const options = chess.moves({ square: 'd7', verbose: true }).filter((move) => move.to === exercise.target)
  assert.deepEqual(options.map((move) => move.promotion).sort(), ['b', 'n', 'q', 'r'])
})

test('the en passant lesson follows a legal pawn advance and removes the pawn on the adjacent square', () => {
  const [exercise] = enPassantExercises
  const prior = new Chess('7k/3p4/8/4P3/8/8/8/K7 b - - 0 1')
  prior.move({ from: 'd7', to: 'd5' })
  assert.equal(prior.fen(), exercise.fen)
  assert.equal(prior.get(exercise.target), undefined)
  assert.equal(prior.move({ from: 'e5', to: exercise.target }).isEnPassant(), true)
  assert.equal(prior.get('d5'), undefined)
})
