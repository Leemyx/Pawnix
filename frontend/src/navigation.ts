import {
  BookOpen, CalendarCheck, ChartNoAxesCombined, FlaskConical, History,
  LayoutGrid, LibraryBig, Settings, Sparkles, Swords, UserRound,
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
      { id: 'replay', label: 'Mistake Replay', icon: History, summary: 'Revisit verified mistakes from completed games.' },
      { id: 'training', label: 'Daily Training', icon: CalendarCheck, summary: 'Practice selected styles from your completed games.' },
      { id: 'play', label: 'Play vs AI', icon: Swords, summary: 'Play offline against Stockfish.', planned: 'Engine play is planned for Phase 8.' },
      { id: 'openings', label: 'Openings', icon: BookOpen, summary: 'Study opening ideas and practice your repertoire.', planned: 'Opening study is planned for Phase 8.' },
    ],
  },
  {
    label: 'Manage',
    sections: [
      { id: 'profile', label: 'Player Profile', icon: UserRound, summary: 'Find recurring weaknesses in your completed games.' },
      { id: 'statistics', label: 'Statistics', icon: ChartNoAxesCombined, summary: 'Review patterns in your games and training.', planned: 'Statistics from your local data are planned for Phase 9.' },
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
  return { section, gameId, gamePly }
}
