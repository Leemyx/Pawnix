import assert from 'node:assert/strict'
import test from 'node:test'
import { Chess } from 'chess.js'
import { rookMateExercises } from '../src/chess/endgameExercises.ts'

test('each rook endgame has exactly one legal mating move', () => {
  for (const exercise of rookMateExercises) {
    const game = new Chess(exercise.fen)
    assert.equal(game.isGameOver(), false)
    const mates = game.moves({ verbose: true }).filter((move) => {
      game.move(move.lan)
      const mate = game.isCheckmate()
      game.undo()
      return mate
    })
    assert.equal(mates.length, 1)
    assert.equal(mates[0].piece, 'r')
    assert.equal(mates[0].to, exercise.target)
  }
})
