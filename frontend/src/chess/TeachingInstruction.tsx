import { MoveToken } from './MovePreview'
import type { Move } from 'chess.js'
import { message, type Message } from '../localization'
import { usePreferences } from '../preferencesContext'
import { describeTeachingMove } from './teachingMove'

export function TeachingInstruction({ move, waiting, showBestArrow = false, best = false }: {
  move?: Move
  waiting: boolean
  showBestArrow?: boolean
  best?: boolean
}) {
  const { preferences } = usePreferences()
  const t = (key: Message) => message(preferences.language, key)
  const cue = move ? describeTeachingMove(move, preferences.language) : undefined
  return <div className="teaching-instruction" role="status" aria-atomic="true">
    {cue ? <>
      <p><strong>{cue.instruction}</strong></p>
      {cue.explanation && <p>{cue.explanation}</p>}
      <div className="teaching-footer">
        <p className="teaching-notation">{t('teachNotation')} <code><MoveToken move={move}>{cue.san}</MoveToken></code></p>
        {showBestArrow && <span className="best-move-key rank-1">{t('teachArrow')}</span>}
        {!showBestArrow && best && <span className="best-move-key rank-1">{t('teachBest')}</span>}
      </div>
    </> : <p>{t(waiting ? 'teachWaiting' : 'teachRun')}</p>}
  </div>
}
