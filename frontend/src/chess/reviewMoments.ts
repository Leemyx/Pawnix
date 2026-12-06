const priorities = new Map([
  ['Missed Brilliance', 0], ['Blunder', 0], ['Brilliant', 0],
  ['Mistake', 1], ['Missed Opportunity', 1], ['Great', 1],
])

export function reviewMoments(moves: readonly {
  Class: string
  Confidence?: string | null
  Played?: { SAN: string } | null
  Best?: { SAN: string } | null
  LossCP?: number | null
}[]) {
  return moves.flatMap((move, index) => {
    const priority = priorities.get(move.Class)
    if (move.Confidence === 'provisional' || priority === undefined || !move.Played?.SAN || !move.Best?.SAN) return []
    return [{ ply: index + 1, played: move.Played.SAN, label: move.Class, priority, loss: move.LossCP ?? 0 }]
  }).sort((a, b) => a.priority - b.priority || b.loss - a.loss || a.ply - b.ply)
    .slice(0, 5).sort((a, b) => a.ply - b.ply)
}
