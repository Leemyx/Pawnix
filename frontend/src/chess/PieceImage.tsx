import type { Piece } from 'chess.js'
import { usePreferences } from '../preferencesContext'

const assets = import.meta.glob<string>(['../assets/pieces/*.svg', '../assets/pieces/kaneo/*.svg'],
  { eager: true, query: '?url', import: 'default' })
const pieceDirectories = { kaneo: '../assets/pieces/kaneo/', chessnut: '../assets/pieces/' } as const
export function pieceSource(theme: keyof typeof pieceDirectories, piece: Piece) {
  return assets[pieceDirectories[theme] + piece.color + piece.type.toUpperCase() + '.svg']
}

export function PieceImage({ piece }: { piece: Piece }) {
  const { preferences } = usePreferences()
  const src = pieceSource(preferences.pieceTheme, piece)
  return <img className="chess-piece" src={src} alt="" draggable={false} />
}
