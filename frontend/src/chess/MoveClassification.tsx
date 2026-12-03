import type { CSSProperties } from 'react'

const classifications = {
  Brilliant: ['!!', '#177d80', 'A strong move with a verified sacrifice.'],
  Great: ['!', '#3678a2', 'A strong move that was especially important in this position.'],
  Best: ['★', '#497329', 'Stockfish preferred this move in the completed analysis.'],
  Excellent: ['✓', '#557538', 'Stockfish found this move close to its preferred move.'],
  Good: ['✓', '#597046', 'A reasonable move in this position.'],
  Inaccuracy: ['!?', '#876426', 'A stronger move was available.'],
  Mistake: ['?', '#985524', 'The move gave up a meaningful part of your position.'],
  Blunder: ['??', '#a53f4c', 'The move let your opponent gain a large advantage or escape a serious threat.'],
  'Missed Opportunity': ['×', '#98605c', 'A stronger chance was available in this position.'],
  'Missed Brilliance': ['×', '#98605c', 'A verified sacrifice offered a stronger chance.'],
  Book: ['book', '#71604b', 'This move follows a known opening line.'],
  'Book Move': ['book', '#71604b', 'This move follows a known opening line.'],
} as const

function classificationInfo(name: string) {
  return Object.hasOwn(classifications, name) ? classifications[name as keyof typeof classifications] : undefined
}

export function classificationLabel(name: string) {
  const info = classificationInfo(name)
  return info ? name + '. ' + info[2] : undefined
}

export function MoveClassification({ name, style, onBoard = false, animate = false }: {
  name: string; style?: CSSProperties; onBoard?: boolean; animate?: boolean
}) {
  const info = classificationInfo(name)
  if (!info) return null
  const [symbol, color] = info
  return <span aria-hidden="true" title={classificationLabel(name)} style={{ ...style, backgroundColor: color }}
    className={'move-classification' + (onBoard ? ' board-classification' : '') + (animate ? ' classification-entrance' : '')}>
    <svg viewBox="0 0 24 24" aria-hidden="true">
      {symbol === 'book' ? <path d="M12 6c-3-2-6-2-9-1v13c3-1 6-1 9 1 3-2 6-2 9-1V5c-3-1-6-1-9 1v13"
        fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinejoin="round" />
        : <text x="12" y="12" dy=".35em" textAnchor="middle">{symbol}</text>}
    </svg>
  </span>
}
