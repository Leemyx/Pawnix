import { MoveToken, MoveLine } from './MovePreview'
import type { intelligence } from '../../wailsjs/go/models'
import type { CSSProperties } from 'react'
import { message, type Language } from '../localization'
import { usePreferences } from '../preferencesContext'
import { formatScore } from './enginePresentation'
import { expectedPointsRole } from './classificationPresentation'

const classifications = {
  Forced: ['→', '#89929E', 'gradeForced', 'gradeForcedHelp'],
  Unclassified: ['…', '#89929E', 'gradeUnclassified', 'gradeUnclassifiedHelp'],
  Brilliant: ['!!', '#1BAAA6', 'gradeBrilliant', 'gradeBrilliantHelp'],
  Great: ['!', '#478AC6', 'gradeGreat', 'gradeGreatHelp'],
  Best: ['★', '#83AE51', 'gradeBest', 'gradeBestHelp'],
  Excellent: ['✓', '#779C50', 'gradeExcellent', 'gradeExcellentHelp'],
  Good: ['✓', '#97A976', 'gradeGood', 'gradeGoodHelp'],
  Inaccuracy: ['?!', '#D7BD43', 'gradeInaccuracy', 'gradeInaccuracyHelp'],
  Mistake: ['?', '#E58D39', 'gradeMistake', 'gradeMistakeHelp'],
  Blunder: ['??', '#D74C4C', 'gradeBlunder', 'gradeBlunderHelp'],
  'Missed Opportunity': ['×', '#CE626F', 'gradeMissedOpportunity', 'gradeMissedOpportunityHelp'],
  'Missed Brilliance': ['×', '#CE626F', 'gradeMissedBrilliance', 'gradeMissedBrillianceHelp'],
  Book: ['book', '#B7956D', 'gradeBook', 'gradeBookHelp'],
  'Book Move': ['book', '#B7956D', 'gradeBookMove', 'gradeBookHelp'],
} as const

function classificationInfo(name: string) {
  return Object.hasOwn(classifications, name) ? classifications[name as keyof typeof classifications] : undefined
}

export function classificationName(name: string, language: Language) {
  const info = classificationInfo(name)
  return info ? message(language, info[2]) : name
}

export function classificationLabel(name: string, language: Language, review?: intelligence.Review, provisional = false) {
  provisional ||= review?.Confidence === 'provisional'
  const info = classificationInfo(name)
  if (!info) return undefined
  const evidence = (name === 'Book' && review?.opening?.name && (review.opening.eco + " " + review.opening.name)) || review?.Played?.Verification?.Compensation ||
    (review?.Best && review.Played?.UCI === review.Best.UCI ? message(language, 'gradePreferred') :
      review?.Best?.Variation?.length ? message(language, 'openingBestLine', { line: review.Best.Variation.join(' ') }) : '')
  return [provisional && message(language, 'gradeProvisional'), message(language, info[2]) + '.', message(language, info[3]), evidence].filter(Boolean).join(' ')
}

export function MoveClassificationBadge({ name, style, onBoard = false, provisional = false, review }: {
  name: string; style?: CSSProperties; onBoard?: boolean; provisional?: boolean; review?: intelligence.Review
}) {
  provisional ||= review?.Confidence === 'provisional'
  const { preferences: { language } } = usePreferences()
  const info = classificationInfo(name)
  if (!info) return null
  const [symbol, color] = info
  return <span data-grade={name} aria-hidden="true" title={classificationLabel(name, language, review, provisional)} style={{ ...style, backgroundColor: color }}
    className={'move-classification' + (onBoard ? ' board-classification' : '') + (provisional ? ' provisional-grade' : '')}>
    <svg viewBox="0 0 24 24" aria-hidden="true">
      {symbol === 'book' ? <path d="M12 6c-3-2-6-2-9-1v13c3-1 6-1 9 1 3-2 6-2 9-1V5c-3-1-6-1-9 1v13"
        fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinejoin="round" />
        : symbol === '★' ? <path d="m12 3 2.7 5.7 6.3.8-4.6 4.4 1.2 6.2-5.6-3-5.6 3 1.2-6.2L3 9.5l6.3-.8z" />
        : symbol === '✓' ? <path d="m6 12 4 4 8-8" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" pathLength="1" />
        : symbol === '→' ? <path d="M5 12h13m-5-5 5 5-5 5" fill="none" stroke="currentColor" strokeWidth="2.1" strokeLinecap="round" strokeLinejoin="round" />
        : <text x="12" y="12" dy=".35em" textAnchor="middle">{symbol}</text>}
    </svg>
  </span>
}

export const MoveClassification = MoveClassificationBadge

export function BoardMoveIndicator({ style, ...props }: Omit<Parameters<typeof MoveClassificationBadge>[0], 'onBoard'>) {
  if (!style) return null
  return <MoveClassificationBadge {...props} onBoard style={style} />
}

export function MoveExplanationPanel({ fen, side, review, perspective = 'w', showLabel = true }: { fen?: string; side?: 'w' | 'b'; review: intelligence.Review; perspective?: 'w' | 'b'; showLabel?: boolean }) {
  const { preferences: { language } } = usePreferences()
  const points = review.ExpectedPoints
  return <>
    {showLabel && <strong>{classificationLabel(review.Class, language, review) ?? review.Class}</strong>}
    {review.opening?.name && review.Class !== 'Book' && <p>{review.opening.eco} · {review.opening.name}</p>}
    {review.Best && review.Played?.Score.kind && <p>Best <MoveToken fen={fen} side={side}>{review.Best.SAN}</MoveToken> {formatScore(review.Best.Score, perspective)} · Played <MoveToken fen={fen} side={side}>{review.Played.SAN}</MoveToken> {formatScore(review.Played.Score, perspective)}</p>}
    {review.Played?.Variation?.length ? <p><MoveLine fen={fen} side={side} line={review.Played.Variation} /> · Depth {review.Played.Depth}{review.Confidence ? ' · ' + review.Confidence : ''}</p> : null}
    {review.Evidence?.length ? <ul>{review.Evidence.map((note, index) => <li key={index}>{note}</li>)}</ul> : null}
    {review.WinChance && <p>Win% · {review.GradingModel === 'win-percent' && !review.MissedMate ? 'Grading scale' : 'Accuracy scale'} · {(100 * review.WinChance.Best).toFixed(1)}% → {(100 * review.WinChance.Played).toFixed(1)}% · Lost {(100 * review.WinChance.Loss).toFixed(1)} percentage points
      {review.Accuracy != null && ' · Accuracy ' + review.Accuracy.toFixed(1) + '%'}</p>}
    {review.Class === 'Book' && review.ObjectiveClass && <p>Engine grade · {classificationName(review.ObjectiveClass, language)}</p>}
    {points && <p>{points.Approximate ? 'Estimated expected points' : 'Stockfish self-play WDL'} · {expectedPointsRole(review)} · {points.Best.toFixed(4)} → {points.Played.toFixed(4)} · Lost {points.Loss.toFixed(4)}</p>}
  </>
}

export function MoveFeedbackToast({ review }: { review: intelligence.Review }) {
  const { preferences: { language } } = usePreferences()
  return <div role="status" className="move-feedback-toast">
    <MoveClassificationBadge name={review.Class} review={review} />
    <span>{classificationName(review.Class, language)}</span>
  </div>
}
