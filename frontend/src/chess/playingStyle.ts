export const playingStyles = ['Automatic', 'Best', 'Aggressive', 'Hyper Aggressive', 'Defensive'] as const
export type PlayingStyle = typeof playingStyles[number]

const key = 'chess-nexus.playing-style'

export function readPlayingStyle(): PlayingStyle {
  try {
    const saved = localStorage.getItem(key)
    return playingStyles.find((style) => style === saved) ?? 'Automatic'
  } catch {
    return 'Automatic'
  }
}

export function savePlayingStyle(style: PlayingStyle) {
  try {
    localStorage.setItem(key, style)
  } catch {
    // The choice still applies to the current session.
  }
}
