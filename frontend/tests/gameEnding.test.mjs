import test from 'node:test'
import assert from 'node:assert/strict'
import { gameEnding } from '../src/chess/gameEnding.ts'

test('the library displays the position after the last recorded move', () => {
  const end = gameEnding('1. f3 e5 2. g4 Qh4# 0-1', 4)
  assert.equal(end.san, 'Qh4#')
  assert.equal(end.from, 'd8')
  assert.equal(end.to, 'h4')
  assert.equal(end.cells[3], null)
  assert.equal(end.cells[39].type, 'q')
  assert.equal(gameEnding('1. e4 e5 1-0', 2).san, 'e5')
})

test('custom starts, promotion and invalid records', () => {
  const end = gameEnding('[SetUp "1"]\n[FEN "8/k1P5/2K5/8/8/8/8/8 w - - 0 1"]\n\n1. c8=R 1-0', 1)
  assert.equal(end.cells[2].type, 'r')
  assert.equal(gameEnding('1. e4 1-0', 2), undefined)
  assert.equal(gameEnding('1. Ke6 1-0', 1), undefined)
})

test('ply validation accounts for a black start on a later move', () => {
  const pgn = '[SetUp "1"]\n[FEN "7k/8/8/8/8/8/8/K6R b - - 0 31"]\n\n31... Kg7 *'
  assert.equal(gameEnding(pgn, 1).san, 'Kg7')
  assert.equal(gameEnding(pgn, 2), undefined)
})
