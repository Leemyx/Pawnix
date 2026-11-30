import assert from 'node:assert/strict'
import { test } from 'node:test'
import { dateSince, ratingBounds, resultRate } from '../src/chess/statisticsModel.ts'

test('date filters count calendar days including the current local date', () => {
  const day = new Date(2026, 10, 30, 23, 50)
  assert.equal(dateSince(0, day), '')
  assert.equal(dateSince(1, day), '2026-11-30')
  assert.equal(dateSince(31, day), '2026-10-31')
})

test('scores count draws as half and missing evidence stays undefined', () => {
  assert.equal(resultRate(0, 0, 0), undefined)
  assert.equal(resultRate(1, 1, 2), 37.5)
  assert.equal(resultRate(0, 2, 0), 50)
  assert.equal(ratingBounds([]), undefined)
  assert.deepEqual(ratingBounds([{ elo: 1200 }]), { low: 1195, high: 1205 })
  assert.deepEqual(ratingBounds([{ elo: 1200 }, { elo: 1300 }]), { low: 1200, high: 1300 })
})
