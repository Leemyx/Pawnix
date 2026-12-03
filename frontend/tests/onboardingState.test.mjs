import assert from 'node:assert/strict'
import test from 'node:test'
import { readOnboarding } from '../src/onboardingState.ts'

test('a fresh workspace starts setup and an existing workspace is not interrupted', () => {
  assert.deepEqual(readOnboarding(null, false), { step: 0, complete: false, experience: 'new' })
  assert.deepEqual(readOnboarding(null, true), { step: 0, complete: true, experience: 'new' })
})

test('valid setup progress resumes and invalid stored values use defaults', () => {
  assert.deepEqual(readOnboarding('{"step":5,"complete":false,"experience":"advanced"}', true),
    { step: 5, complete: false, experience: 'advanced' })
  assert.deepEqual(readOnboarding('{"step":90,"complete":"done","experience":"expert"}', false),
    { step: 0, complete: false, experience: 'new' })
})
