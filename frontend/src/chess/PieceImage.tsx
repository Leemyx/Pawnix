import type { Piece } from 'chess.js'
import { usePreferences } from '../preferencesContext'

const assets = import.meta.glob<string>(['../assets/pieces/*.svg', '../assets/pieces/kaneo/*.svg'],
  { eager: true, query: '?url', import: 'default' })
const pieceDirectories = { kaneo: '../assets/pieces/kaneo/', chessnut: '../assets/pieces/' } as const
export function PieceImage({ piece }: { piece: Piece }) {
  const { preferences } = usePreferences()
  const src = assets[pieceDirectories[preferences.pieceTheme] + piece.color + piece.type.toUpperCase() + '.svg']
  return <img className="chess-piece" src={src} alt="" draggable={false} />
}
