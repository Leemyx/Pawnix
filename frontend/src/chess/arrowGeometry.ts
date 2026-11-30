import type { Square } from 'chess.js'

export type BoardMove = { from: Square; to: Square }

export function arrowGeometry(order: readonly Square[], { from, to }: BoardMove) {
  const start = order.indexOf(from)
  const end = order.indexOf(to)
  if (start < 0 || end < 0 || start === end) return undefined

  const x = start % 8 + .5
  const y = Math.floor(start / 8) + .5
  const endX = end % 8 + .5
  const endY = Math.floor(end / 8) + .5
  const dx = endX - x
  const dy = endY - y
  // In standard chess only a knight moves two squares along one axis and
  // one along the other. This also handles secondary arrows and legal hints.
  const bent = Math.abs(dx * dy) === 2
  const firstLength = bent ? 2 : Math.hypot(dx, dy)
  const firstX = bent && Math.abs(dx) < 2 ? 0 : dx / firstLength
  const firstY = bent && Math.abs(dy) < 2 ? 0 : dy / firstLength
  const lastX = bent ? dx - firstX * 2 : firstX
  const lastY = bent ? dy - firstY * 2 : firstY
  const tipX = endX - lastX * .10
  const tipY = endY - lastY * .10
  const baseX = tipX - lastX * .40
  const baseY = tipY - lastY * .40
  const shaftStart = `M ${x + firstX * .14} ${y + firstY * .14}`
  let shaft = `${shaftStart} L ${baseX} ${baseY}`
  if (bent) {
    const elbowX = x + firstX * 2
    const elbowY = y + firstY * 2
    const radius = .22
    shaft = `${shaftStart} L ${elbowX - firstX * radius} ${elbowY - firstY * radius} Q ${elbowX} ${elbowY} ${elbowX + lastX * radius} ${elbowY + lastY * radius} L ${baseX} ${baseY}`
  }
  return {
    shaft,
    head: [[tipX, tipY], [baseX - lastY * .23, baseY + lastX * .23], [baseX + lastY * .23, baseY - lastX * .23]],
  }
}
