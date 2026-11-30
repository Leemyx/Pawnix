export const ratingCategories = ['bullet', 'blitz', 'rapid', 'daily'] as const

export function dateSince(days: number, now = new Date()) {
  if (!days) return ''
  const start = new Date(now)
  start.setDate(start.getDate() - days + 1)
  return [start.getFullYear(), start.getMonth() + 1, start.getDate()].map((part) => String(part).padStart(2, '0')).join('-')
}

export function resultRate(wins: number, draws: number, losses: number) {
  const total = wins + draws + losses
  return total ? 100 * (wins + draws / 2) / total : undefined
}

export function ratingBounds(points: { elo: number }[]) {
  if (!points.length) return undefined
  const low = Math.min(...points.map((point) => point.elo))
  const high = Math.max(...points.map((point) => point.elo))
  return { low: low === high ? low - 5 : low, high: low === high ? high + 5 : high }
}
