import type { Square } from 'chess.js'

export type BoardMove = { from: Square; to: Square }
export type BoardCue = BoardMove & { knight?: boolean }

export function arrowGeometry(order: readonly Square[], { from, to, knight }: BoardCue) {
  const start = order.indexOf(from)
  const end = order.indexOf(to)
  if (start < 0 || end < 0 || start === end) return undefined

  const x = start % 8 + .5
  const y = Math.floor(start / 8) + .5
  const endX = end % 8 + .5
  const endY = Math.floor(end / 8) + .5
  const dx = endX - x
  const dy = endY - y
  const bent = knight && Math.abs(dx * dy) === 2
  const firstLength = bent ? 2 : Math.hypot(dx, dy)
  const firstX = bent && Math.abs(dx) < 2 ? 0 : dx / firstLength
  const firstY = bent && Math.abs(dy) < 2 ? 0 : dy / firstLength
  const lastX = bent ? dx - firstX * 2 : firstX
  const lastY = bent ? dy - firstY * 2 : firstY
  const tipX = endX + lastX * .24
  const tipY = endY + lastY * .24
  const baseX = endX - lastX * .27
  const baseY = endY - lastY * .27
  return {
    start: [x + firstX * .19, y + firstY * .19],
    corner: bent ? [x + firstX * 2, y + firstY * 2] : undefined,
    base: [baseX, baseY],
    head: [[tipX, tipY], [baseX - lastY * .24, baseY + lastX * .24], [baseX + lastY * .24, baseY - lastX * .24]],
  }
}
