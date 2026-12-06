import { useState } from 'react'
import type { Move } from 'chess.js'
import type { intelligence } from '../../wailsjs/go/models'
import { usePreferences } from '../preferencesContext'
import { classificationName, MoveClassificationBadge } from './MoveClassification'

export function ClassificationSummary({ reviews, moves, ply, onJump }: {
  reviews: readonly intelligence.Review[]
  moves: readonly Move[]
  ply: number
  onJump: (ply: number) => void
}) {
  const { preferences } = usePreferences()
  const [filter, setFilter] = useState('')
  const counts = new Map<string, { w: number; b: number }>()
  for (const [index, review] of reviews.entries()) {
    const side = moves[index]?.color
    if (!side) continue
    const count = counts.get(review.Class) ?? { w: 0, b: 0 }
    count[side] += 1
    counts.set(review.Class, count)
  }
  return <section className="review-moments" aria-label="Move classifications">
    <table className="classification-counts">
      <thead><tr><th scope="col">Classification</th><th scope="col">White</th><th scope="col">Black</th></tr></thead>
      <tbody>{[...counts].sort(([a], [b]) => a.localeCompare(b)).map(([name, count]) =>
        <tr key={name}><th scope="row"><button className="chess-button" type="button" aria-pressed={filter === name}
          onClick={() => setFilter(filter === name ? '' : name)}>{classificationName(name, preferences.language)}
          {preferences.moveClassifications && <MoveClassificationBadge name={name} />}</button></th><td>{count.w}</td><td>{count.b}</td></tr>)}</tbody>
    </table>
    <ClassifiedMoveList reviews={reviews} moves={moves} ply={ply} filter={filter} onJump={onJump} />
  </section>
}

export function ClassifiedMoveList({ reviews, moves, ply, filter, onJump }: {
  reviews: readonly intelligence.Review[]
  moves: readonly Move[]
  ply: number
  filter: string
  onJump: (ply: number) => void
}) {
  const { preferences: { language } } = usePreferences()
  const options = reviews.flatMap((review, index) => filter && review.Class !== filter
    ? []
    : [{ review, move: moves[index], ply: index + 1 }])
  const selection = options.some((entry) => entry.ply === ply) ? ply : ''
  return <label className="review-move-picker">Reviewed move
    <select className="chess-field" value={selection} onChange={(event) => onJump(Number(event.target.value))}>
      <option value="" disabled>Select a move</option>
      <option value={0}>Starting position</option>
      {options.map((entry) => <option key={entry.ply} value={entry.ply}>
        {entry.move ? entry.move.before.split(' ')[5] + (entry.move.color === 'w' ? '. ' : '… ') : entry.ply + '. '}
        {entry.review.Played?.SAN ?? entry.move?.san} · {classificationName(entry.review.Class, language)}
      </option>)}
    </select>
  </label>
}
