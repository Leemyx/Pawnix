export function playerSide(game: { white: string; black: string } | undefined, player: string): 'w' | 'b' | '' {
  if (!game) return ''
  const normalize = (name: string) => name.trim().toLowerCase()
  const name = normalize(player)
  if (!name || name === '?') return ''
  const white = normalize(game.white) === name
  const black = normalize(game.black) === name
  return white === black ? '' : white ? 'w' : 'b'
}
