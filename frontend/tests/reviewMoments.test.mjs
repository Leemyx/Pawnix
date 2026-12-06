import assert from 'node:assert/strict'
import test from 'node:test'
import { reviewMoments } from '../src/chess/reviewMoments.ts'

test('recap caps the strongest reviewed moments and keeps their original half-moves', () => {
  const move = (Class, LossCP) => ({ Class, LossCP, Played: { SAN: 'e4' }, Best: { SAN: 'd4' } })
  const results = [
    move('Good'), move('Mistake', 60), move('Blunder', 200), { Class: 'Blunder' },
    move('Brilliant'), move('Missed Brilliance', 100), move('Great'), move('Missed Opportunity', 125),
    move('Blunder', 204),
  ]
  const recap = reviewMoments(results)
  assert.deepEqual(recap.map((item) => item.ply), [3, 5, 6, 8, 9])
  assert.equal(recap[1].label, 'Brilliant')
  assert.deepEqual(reviewMoments([move('Good'), { ...move('Blunder'), Best: null }, { ...move('Blunder'), Confidence: 'provisional' }]), [])
})
