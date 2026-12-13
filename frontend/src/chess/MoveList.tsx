import { MoveToken } from './MovePreview'
import { memo, useEffect, useMemo, useRef } from 'react'
import type { Move } from 'chess.js'
import { History } from 'lucide-react'
import type { intelligence } from '../../wailsjs/go/models'
import { usePreferences } from '../preferencesContext'
import { message, type Message } from '../localization'
import { classificationLabel, MoveClassification } from './MoveClassification'

export const MoveList = memo(function MoveList({ side, moves, ply, reviews, onJump, visible, provisional = false }: {
  side?: 'w' | 'b'; moves: Move[]; ply: number; reviews?: readonly (intelligence.Review | undefined)[]; onJump: (ply: number) => void; visible: boolean; provisional?: boolean
}) {
  const { preferences: { language } } = usePreferences()
  const t = (key: Message) => message(language, key)
  const active = useRef<HTMLButtonElement>(null)
  const list = useRef<HTMLDivElement>(null)
  const rows = useMemo(() => {
    const numbers = new Map<string, { white?: number; black?: number }>()
    moves.forEach((move, index) => {
      const number = move.before.split(' ')[5]
      const row = numbers.get(number) ?? {}
      if (move.color === 'w') row.white = index + 1
      else row.black = index + 1
      numbers.set(number, row)
    })
    return Array.from(numbers)
  }, [moves])

  useEffect(() => {
    if (!visible || !list.current || !active.current) return
    const container = list.current.getBoundingClientRect()
    const button = active.current.getBoundingClientRect()
    if (button.bottom > container.bottom) list.current.scrollTop += button.bottom - container.bottom + 4
    if (button.top < container.top) list.current.scrollTop += button.top - container.top - 4
  }, [ply, visible])

  function entry(index?: number) {
    if (index === undefined) return <span className="move-blank">…</span>
    const move = moves[index - 1]
    const review = reviews?.[index - 1]
    const classification = review?.Played?.UCI === move.lan ? review?.Class : undefined
    const label = classification && classificationLabel(classification, language, review, provisional)
    return <button className="move-entry" type="button" aria-current={index === ply ? 'step' : undefined}
      aria-label={label ? move.san + ', ' + label : undefined} title={label || undefined}
      ref={index === ply ? active : undefined} onClick={() => onJump(index)}>
      <MoveToken move={move} side={side}>{move.san}</MoveToken>{classification && <MoveClassification name={classification} review={review} provisional={provisional} />}
    </button>
  }

  return (
    <section className="panel move-panel" aria-label={t('labHistory')}>
      <header className="move-heading">
        <History size={17} aria-hidden="true" /><h2>{t('labHistory')}</h2>
      </header>
      <div ref={list} className="move-list" aria-label={t('labRecordedMoves')}>
        {rows.length === 0 && <p>{t('labEmptyHistory')}</p>}
        {rows.map(([number, row]) => (
          <div className="move-row" key={number}>
            <span className="move-number">{number}.</span>{entry(row.white)}{entry(row.black)}
          </div>
        ))}
      </div>
    </section>
  )
})
