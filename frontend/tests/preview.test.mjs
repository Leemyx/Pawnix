import test from 'node:test'
import assert from 'node:assert/strict'
import { Chess } from 'chess.js'
import { previewMove, previewCells } from '../src/chess/preview.ts'

test('profile alternatives share one root, continuations advance from that root', () => {
  const board = new Chess()
  board.loadPgn('1. d4 e5 2. Nf3 Nc6 *')
  const fen = board.fen()
  const played = previewMove(fen, ['Nxe5'], 0)
  const best = previewMove(fen, ['Nbd2'], 0)
  assert.equal(played.lan, 'f3e5')
  assert.equal(played.captured, 'p')
  assert.equal(best.lan, 'b1d2')
  const reply = previewMove(fen, ['Nbd2', 'exd4'], 1)
  assert.equal(reply.before, best.after)
  assert.equal(previewCells(reply, 'w')[0].square, 'a8')
  assert.equal(previewCells(reply, 'b')[0].square, 'h1')
  assert.equal(previewCells(reply, 'b').find(c => c.square === 'd2').piece.type, 'n')
})

test('special moves show the resulting board and invalid lines stop safely', () => {
  const fen = '8/k1P5/2K5/8/8/8/8/8 w - - 0 1'
  assert.equal(previewMove(fen, ['c7c8r'], 0).san, 'c8=R')
  assert.equal(previewMove(fen, ['Qh5'], 0), undefined)
  assert.equal(previewMove('invalid', ['e4'], 0), undefined)
  const castle = previewMove('4k3/8/8/8/8/8/8/4K2R w K - 0 1', ['O-O'], 0)
  assert.equal(new Chess(castle.after).get('f1').type, 'r')
})
