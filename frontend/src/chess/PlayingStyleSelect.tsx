import { playingStyles, type PlayingStyle } from './playingStyle'
import { usePreferences } from '../preferencesContext'
import { message, type Message } from '../localization'

const styleLabels = {
  Automatic: 'playingAutomatic', Best: 'playingBest', Aggressive: 'playingAggressive',
  'Hyper Aggressive': 'playingHyperAggressive', Defensive: 'playingDefensive',
} as const satisfies Record<PlayingStyle, Message>

export function PlayingStyleSelect({ value, onChange }: {
  value: PlayingStyle
  onChange: (style: PlayingStyle) => void
}) {
  const { preferences: { language } } = usePreferences()
  return (
    <select className="chess-button" aria-label={message(language, 'playingStyle')} value={value} onChange={(event) => {
      const style = playingStyles.find((item) => item === event.target.value)
      if (style) onChange(style)
    }}>
      {playingStyles.map((style) => <option key={style} value={style}>{message(language, styleLabels[style])}</option>)}
    </select>
  )
}
