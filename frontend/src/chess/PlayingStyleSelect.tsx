import { playingStyles, type PlayingStyle } from './playingStyle'

export function PlayingStyleSelect({ value, onChange }: {
  value: PlayingStyle
  onChange: (style: PlayingStyle) => void
}) {
  return (
    <select className="chess-button" aria-label="Playing style" value={value} onChange={(event) => {
      const style = playingStyles.find((item) => item === event.target.value)
      if (style) onChange(style)
    }}>
      {playingStyles.map((style) => <option key={style}>{style}</option>)}
    </select>
  )
}
