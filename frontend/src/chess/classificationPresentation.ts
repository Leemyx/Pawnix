import type { Square } from 'chess.js'
import type { Preferences } from '../preferences'

type Motion = Preferences['classificationAnimationMode']

export function boardIndicatorPosition(order: readonly Square[], destination: Square) {
  const index = order.indexOf(destination)
  if (index < 0) return undefined
  return { gridColumn: index % 8 + 1, gridRow: Math.floor(index / 8) + 1 }
}

const animatedReviews = new WeakSet<object>()

export function consumeClassificationAnimation(review: object, mode: Motion, reducedMotion: boolean) {
  if (animatedReviews.has(review)) return undefined
  animatedReviews.add(review)
  if (mode === 'off' || reducedMotion) return undefined
  return 'classification-' + mode
}
