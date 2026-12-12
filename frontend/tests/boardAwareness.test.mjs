import assert from 'node:assert/strict'
import test from 'node:test'
import { Chess } from 'chess.js'
import { awarenessRegion, inspectAwareness, replayAwarenessLine } from '../src/chess/boardAwareness.ts'

test('a losing hypothetical queen capture does not distract from winning the queen', () => {
  for (const fen of ['6k1/8/8/3q4/3P1N2/2P5/8/6K1 w - - 0 1', '6k1/8/2p5/3p1n2/3Q4/8/8/6K1 b - - 0 1']) {
    const observations = inspectAwareness(new Chess(fen))
    assert.equal(observations[0].category, 'tactical-opportunity')
    assert.equal(observations[0].focus.type, 'q')
    assert.ok(!observations.some(item => item.category === 'immediate-danger'))
  }
})

test('a pinned defender cannot recapture after the attack', () => {
  const hints = inspectAwareness(new Chess('4k3/4n3/8/3p4/8/8/8/K2QR3 w - - 0 1'))
  const target = hints.find(item => item.focus.square === 'd5')
  assert.deepEqual(target.evidence.defenders, [])
})

test('a check takes priority for either color, with evidence for the attacking square', () => {
  for (const [fen, king] of [
    ['4k3/8/8/4r3/8/8/8/4K3 w - - 0 1', 'e1'],
    ['4k3/8/8/4R3/8/8/8/4K3 b - - 0 1', 'e8'],
  ]) {
    const [hint] = inspectAwareness(new Chess(fen))
    assert.equal(hint.category, 'king-safety')
    assert.equal(hint.focus.square, king)
    assert.deepEqual(hint.evidence, { kind: 'check', attackers: ['e5'] })
    assert.deepEqual(hint.hintLevels, [1, 2, 3, 4])
  }
})

test('ranks a threatened undefended rook first and distinguishes covered pieces', () => {
  const [hanging] = inspectAwareness(new Chess('7k/8/8/3p4/4R3/8/8/K7 w - - 0 1'))
  assert.equal(hanging.category, 'hanging-piece')
  assert.equal(hanging.focus.square, 'e4')
  assert.deepEqual(hanging.evidence, { kind: 'capture', attackers: ['d5'], defenders: [], hypothetical: true })
  const [covered] = inspectAwareness(new Chess('7k/8/8/3p4/4R3/3P4/8/K7 w - - 0 1'))
  assert.equal(covered.category, 'immediate-danger')
  assert.deepEqual(covered.evidence.defenders, ['d3'])
})

test('pinned attackers cannot supply capture evidence and en passant points at the pawn', () => {
  const pinned = inspectAwareness(new Chess('4k3/4n3/8/3Q4/8/8/8/K3R3 w - - 0 1'))
  assert.ok(!pinned.some((hint) => hint.focus.square === 'd5' && hint.evidence.kind === 'capture'))
  const ep = inspectAwareness(new Chess('7k/8/8/3pP3/8/8/8/K7 w - d6 0 1'))
  const capture = ep.find((hint) => hint.category === 'tactical-opportunity')
  assert.equal(capture.focus.square, 'd5')
  assert.deepEqual(capture.evidence, { kind: 'capture', attackers: ['e5'], defenders: [], hypothetical: false })
})

test('quiet and terminal positions can yield no observation', () => {
  assert.deepEqual(inspectAwareness(new Chess('7k/7p/8/8/8/8/P7/K7 w - - 0 1')), [])
  assert.deepEqual(inspectAwareness(new Chess('7k/6Q1/5K2/8/8/8/8/8 b - - 0 1')), [])
})

test('directional hints follow board orientation and continuations replay only legal UCI', () => {
  assert.deepEqual(awarenessRegion('b7', 'w'), { horizontal: 'left', vertical: 'top' })
  assert.deepEqual(awarenessRegion('b7', 'b'), { horizontal: 'right', vertical: 'bottom' })
  const fen = new Chess().fen()
  assert.deepEqual(replayAwarenessLine(fen, ['e2e4', 'e7e5']).map((move) => move.san), ['e4', 'e5'])
  assert.deepEqual(replayAwarenessLine(fen, ['e2e4', 'e4e5']), [])
  const promotion = replayAwarenessLine('7k/P7/8/8/8/8/8/K7 w - - 0 1', ['a7a8n'])
  assert.equal(promotion[0].promotion, 'n')
})
