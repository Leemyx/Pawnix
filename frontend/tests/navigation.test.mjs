import assert from 'node:assert/strict'
import test from 'node:test'
import { currentRoute, lessonGroups, navigation } from '../src/navigation.ts'

test('board awareness and mistake replay have separate named destinations', () => {
  const menu = navigation.flatMap((group) => group.sections)
  assert.ok(menu.some((section) => section.id === 'awareness'))
  assert.equal(menu.filter((section) => section.id === 'replay').length, 1)
  for (const id of ['awareness', 'replay']) {
    globalThis.window = { location: { hash: '#' + id } }
    assert.equal(currentRoute().section.id, id)
  }
})

test('opens profile examples at a valid position and preserves plain game links', () => {
  globalThis.window = { location: { hash: '#analysis/42/13' } }
  assert.equal(currentRoute().gameId, 42)
  assert.equal(currentRoute().gamePly, 13)
  window.location.hash = '#analysis/42'
  assert.equal(currentRoute().gamePly, 0)
  window.location.hash = '#analysis/42/9007199254740992'
  assert.equal(currentRoute().gamePly, 0)
  window.location.hash = '#profile'
  assert.equal(currentRoute().section.id, 'profile')
  assert.equal(currentRoute().gameId, undefined)
})

test('all lesson routes resolve inside a single sidebar chapter', () => {
  const menu = navigation.flatMap((group) => group.sections)
  assert.equal(menu.filter((section) => section.id === 'lessons').length, 1)
  for (const lesson of lessonGroups.flatMap((group) => group.items)) {
    assert.ok(!menu.some((section) => section.id === lesson.id))
    for (const hash of ['#lessons/' + lesson.id, '#' + lesson.id]) {
      globalThis.window = { location: { hash } }
      assert.equal(currentRoute().section.id, 'lessons')
      assert.equal(currentRoute().lesson, lesson)
    }
  }
  for (const hash of ['#lessons', '#lessons/unknown']) {
    globalThis.window = { location: { hash } }
    assert.equal(currentRoute().section.id, 'lessons')
    assert.equal(currentRoute().lesson, undefined)
  }
})

test('settings links open the requested category and invalid categories use General', () => {
  globalThis.window = { location: { hash: '#settings/engines' } }
  assert.equal(currentRoute().settingsSection, 'engines')
  window.location.hash = '#settings/storage'
  assert.equal(currentRoute().settingsSection, 'storage')
  window.location.hash = '#settings/invalid'
  assert.equal(currentRoute().settingsSection, 'general')
})
