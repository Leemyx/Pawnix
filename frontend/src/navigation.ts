import {
  BookOpen, CalendarCheck, ChartNoAxesCombined, FlaskConical, History,
  Grid3X3, LayoutGrid, LibraryBig, Settings, Sparkles, Swords, UserRound,
  type LucideIcon,
} from 'lucide-react'

export type Section = {
  id: string
  label: string
  icon: LucideIcon
  summary?: string
  planned?: string
}

export const overview: Section = { id: 'overview', label: 'Overview', icon: LayoutGrid }
export const settings: Section = { id: 'settings', label: 'Settings', icon: Settings }
export const settingsSections = ['general', 'analysis', 'engines', 'storage'] as const

export const navigation: { label: string; sections: Section[] }[] = [
  {
    label: 'Workspace',
    sections: [
      overview,
      { id: 'games', label: 'My Games', icon: LibraryBig, summary: 'Import, find, and reopen games stored on this device.' },
      { id: 'analysis', label: 'Analysis Lab', icon: FlaskConical, summary: 'Play through games and explore positions on the board.' },
      { id: 'coach', label: 'AI Coach', icon: Sparkles, summary: 'Configure optional LM Studio explanations for verified moves.' },
    ],
  },
  {
    label: 'Training',
    sections: [
      { id: 'coordinates', label: 'Board Coordinates', icon: Grid3X3, summary: 'Learn to find squares by their letter and number.' },
      { id: 'rook', label: 'Rook Lesson', icon: BookOpen, summary: 'Practice moving and capturing with a rook.' },
      { id: 'bishop', label: 'Bishop Lesson', icon: BookOpen, summary: 'Practice moving and capturing along diagonals.' },
      { id: 'pieces', label: 'More Piece Lessons', icon: BookOpen, summary: 'Learn the moves of the knight, queen, king, and pawn.' },
      { id: 'special-moves', label: 'Special Moves', icon: BookOpen, summary: 'Practice castling, pawn promotion, and en passant.' },
      { id: 'check-lesson', label: 'Check, Mate & Stalemate', icon: BookOpen, summary: 'Look for a king in danger and find out when a game ends.' },
      { id: 'tactics-lessons', label: 'Basic Tactics', icon: BookOpen, summary: 'Practice forks, pins, skewers, and back-rank checkmates.' },
      { id: 'rook-mate-lesson', label: 'Rook and Queen Endgames', icon: BookOpen, summary: 'Checkmate with your king and a rook or queen, and avoid stalemate.' },
      { id: 'opening-principles', label: 'Opening Principles', icon: BookOpen, summary: 'Bring your pieces into play, control the center, and prepare to castle.' },
      { id: 'replay', label: 'Mistake Replay', icon: History, summary: 'Revisit verified mistakes from completed games.' },
      { id: 'training', label: 'Daily Training', icon: CalendarCheck, summary: 'Practice selected styles from your completed games.' },
      { id: 'play', label: 'Play vs AI', icon: Swords, summary: 'Play offline against Stockfish.' },
      { id: 'openings', label: 'Openings', icon: BookOpen, summary: 'Study opening ideas and practice your repertoire.' },
    ],
  },
  {
    label: 'Manage',
    sections: [
      { id: 'profile', label: 'Player Profile', icon: UserRound, summary: 'Find recurring weaknesses in your completed games.' },
      { id: 'statistics', label: 'Statistics', icon: ChartNoAxesCombined, summary: 'Track results, ratings and Stockfish-reviewed moves.' },
      settings,
    ],
  },
]

export function currentRoute() {
  const [id, game, ply] = window.location.hash.slice(1).split('/')
  const section = navigation.flatMap((group) => group.sections).find((section) => section.id === id) ?? overview
  const candidate = /^\d+$/.test(game ?? '') ? Number(game) : 0
  const gameId = section.id === 'analysis' && Number.isSafeInteger(candidate) && candidate > 0 ? candidate : undefined
  const cursor = /^\d+$/.test(ply ?? '') ? Number(ply) : 0
  const gamePly = gameId && Number.isSafeInteger(cursor) ? cursor : 0
  const settingsSection = section.id === 'settings' ? settingsSections.find((area) => area === game) ?? 'general' : 'general'
  return { section, gameId, gamePly, settingsSection }
}
