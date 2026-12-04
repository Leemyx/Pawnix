import assert from 'node:assert/strict'
import test from 'node:test'
import { catalogs, languages, message } from '../src/localization.ts'
import { parsePreferences } from '../src/preferences.ts'

test('translation catalogs cover all English message keys', () => {
  const expected = Object.keys(catalogs.en).sort()
  for (const language of languages) {
    assert.deepEqual(Object.keys(catalogs[language]).sort(), expected)
    assert.ok(Object.values(catalogs[language]).every((label) => label.trim().length))
  }
})

test('unsupported language settings and missing messages fall back to English', () => {
  assert.equal(parsePreferences('{"language":"ro"}').language, 'ro')
  assert.equal(parsePreferences('{"language":"ru"}').language, 'ru')
  assert.equal(parsePreferences('{"language":"unknown"}').language, 'en')
  assert.equal(message('unknown', 'games'), 'My Games')
  const original = catalogs.ro.games
  try {
    delete catalogs.ro.games
    assert.equal(message('ro', 'games'), 'My Games')
  } finally {
    catalogs.ro.games = original
  }
})

test('interpolates localized step numbers and keeps chess coordinates verbatim', () => {
  assert.equal(message('ro', 'setupStep', { current: 2, total: 8 }), 'Pasul 2 din 8')
  assert.equal(message('ru', 'findSquare', { square: 'h8' }), 'Найдите клетку h8')
  assert.equal(message('unknown', 'setupStep', { current: 1, total: 8 }), 'Step 1 of 8')
  assert.equal(message('ro', 'openingRepertoireMove', { move: 'Nf3' }), 'Mutarea din repertoriu este Nf3.')
  assert.equal(message('ru', 'exerciseStep', { current: 2, total: 3 }), 'Упражнение 2 из 3')
  assert.equal(message('ro', 'openingDepartureMoves', { actual: 'd3', expected: 'c3' }), 'Jucat: d3 · În variantă: c3')
  assert.equal(message('ru', 'openingBestLine', { line: 'Nf3 O-O' }), 'Лучший вариант: Nf3 O-O')
  assert.match(message('ro', 'lessonRookFilePrompt'), /d7/)
  assert.match(message('ru', 'lessonCheckCheckEscape'), /b8/)
})
