import assert from 'node:assert/strict'
import test from 'node:test'
import { catalogs, languages, message } from '../src/localization.ts'
import { parsePreferences } from '../src/preferences.ts'

test('navigation catalogs cover all English message keys', () => {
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
