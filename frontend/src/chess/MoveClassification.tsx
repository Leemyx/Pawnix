import type { CSSProperties } from 'react'
import { message, type Language } from '../localization'
import { usePreferences } from '../preferencesContext'

const classifications = {
  Brilliant: ['!!', '#177d80', 'gradeBrilliant', 'gradeBrilliantHelp'],
  Great: ['!', '#3678a2', 'gradeGreat', 'gradeGreatHelp'],
  Best: ['★', '#497329', 'gradeBest', 'gradeBestHelp'],
  Excellent: ['✓', '#557538', 'gradeExcellent', 'gradeExcellentHelp'],
  Good: ['✓', '#597046', 'gradeGood', 'gradeGoodHelp'],
  Inaccuracy: ['!?', '#876426', 'gradeInaccuracy', 'gradeInaccuracyHelp'],
  Mistake: ['?', '#985524', 'gradeMistake', 'gradeMistakeHelp'],
  Blunder: ['??', '#a53f4c', 'gradeBlunder', 'gradeBlunderHelp'],
  'Missed Opportunity': ['×', '#98605c', 'gradeMissedOpportunity', 'gradeMissedOpportunityHelp'],
  'Missed Brilliance': ['×', '#98605c', 'gradeMissedBrilliance', 'gradeMissedBrillianceHelp'],
  Book: ['book', '#71604b', 'gradeBook', 'gradeBookHelp'],
  'Book Move': ['book', '#71604b', 'gradeBookMove', 'gradeBookHelp'],
} as const

function classificationInfo(name: string) {
  return Object.hasOwn(classifications, name) ? classifications[name as keyof typeof classifications] : undefined
}

export function classificationName(name: string, language: Language) {
  const info = classificationInfo(name)
  return info ? message(language, info[2]) : name
}

export function classificationLabel(name: string, language: Language) {
  const info = classificationInfo(name)
  return info ? message(language, info[2]) + '. ' + message(language, info[3]) : undefined
}

export function MoveClassification({ name, style, onBoard = false, animate = false }: {
  name: string; style?: CSSProperties; onBoard?: boolean; animate?: boolean
}) {
  const { preferences: { language } } = usePreferences()
  const info = classificationInfo(name)
  if (!info) return null
  const [symbol, color] = info
  return <span aria-hidden="true" title={classificationLabel(name, language)} style={{ ...style, backgroundColor: color }}
    className={'move-classification' + (onBoard ? ' board-classification' : '') + (animate ? ' classification-entrance' : '')}>
    <svg viewBox="0 0 24 24" aria-hidden="true">
      {symbol === 'book' ? <path d="M12 6c-3-2-6-2-9-1v13c3-1 6-1 9 1 3-2 6-2 9-1V5c-3-1-6-1-9 1v13"
        fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinejoin="round" />
        : <text x="12" y="12" dy=".35em" textAnchor="middle">{symbol}</text>}
    </svg>
  </span>
}
