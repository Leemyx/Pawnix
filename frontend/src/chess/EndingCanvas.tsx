import { useEffect, useRef, useState } from 'react'
import { usePreferences } from '../preferencesContext'
import { pieceSource, PieceImage } from './PieceImage'
import type { Ending } from './gameEnding'

// One raster per piece and theme, shared across every card and page.
const size = 48
const sprites = new Map<string, Promise<HTMLCanvasElement>>()

function sprite(src: string) {
  const cached = sprites.get(src)
  if (cached) return cached
  const image = new Image()
  image.src = src
  const ready = image.decode().then(() => {
    const tile = document.createElement('canvas')
    tile.width = tile.height = size
    const ctx = tile.getContext('2d')
    if (!ctx) throw new Error('Canvas unavailable')
    ctx.drawImage(image, 2.5, 2.5, size - 5, size - 5)
    return tile
  })
  sprites.set(src, ready)
  return ready
}

export function EndingCanvas({ ending }: { ending: Ending }) {
  const ref = useRef<HTMLCanvasElement>(null)
  const { preferences: { pieceTheme } } = usePreferences()
  const [fallback, setFallback] = useState(false)
  useEffect(() => {
    const canvas = ref.current
    if (!canvas) return
    let current = true
    const tiles = ending.cells.map(piece => piece && sprite(pieceSource(pieceTheme, piece)))
    void Promise.all(tiles).then(images => {
      if (!current) return
      const ctx = canvas.getContext('2d')
      if (!ctx) throw new Error('Canvas unavailable')
      ctx.clearRect(0, 0, canvas.width, canvas.height)
      images.forEach((image, i) => {
        const rank = Math.floor(i / 8)
        const x = i % 8 * size
        const y = rank * size
        const square = 'abcdefgh'[i % 8] + (8 - rank)
        if (square === ending.from || square === ending.to) {
          ctx.fillStyle = '#ffd34670'
          ctx.fillRect(x, y, size, size)
          ctx.strokeStyle = '#ffd25e'
          ctx.lineWidth = 4
          ctx.strokeRect(x + 2, y + 2, size - 4, size - 4)
        }
        if (image) ctx.drawImage(image, x, y)
      })
    }).catch(() => { if (current) setFallback(true) })
    return () => { current = false }
  }, [ending, pieceTheme])

  if (fallback) return <div className="san-grid">{ending.cells.map((piece, i) => {
    const square = 'abcdefgh'[i % 8] + (8 - Math.floor(i / 8))
    return <div key={square} data-mark={square === ending.from || square === ending.to || undefined}>
      {piece && <PieceImage piece={piece} />}
    </div>
  })}</div>
  return <canvas ref={ref} width={size * 8} height={size * 8} aria-hidden="true" />
}
