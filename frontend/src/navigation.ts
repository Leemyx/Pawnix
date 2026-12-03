import {
  BookOpen, CalendarCheck, ChartNoAxesCombined, FlaskConical, History,
  LayoutGrid, LibraryBig, Settings, Sparkles, Swords, UserRound,
  type LucideIcon,
} from 'lucide-react'
import type { Message } from './localization'

export type Section = {
  id: Message
  label: string
  icon: LucideIcon
  summary?: string
  planned?: string
}

export const overview: Section = { id: 'overview', label: 'Overview', icon: LayoutGrid }
export const settings: Section = { id: 'settings', label: 'Settings', icon: Settings }
const welcome: Section = { id: 'welcome', label: 'Get started', icon: Sparkles }
export const settingsSections = ['general', 'analysis', 'engines', 'coach', 'storage'] as const

const lessons: Section = { id: 'lessons', label: 'Lessons', icon: BookOpen, summary: 'Learn chess step by step on the board.' }

export const lessonGroups = [
  { label: 'Board and rules', items: [
    { id: 'coordinates', label: 'Board Coordinates', summary: 'Find squares by letter and number.' },
    { id: 'rook', label: 'Rook Lesson', summary: 'Move and capture along rows and columns.' },
    { id: 'bishop', label: 'Bishop Lesson', summary: 'Move and capture along diagonals.' },
    { id: 'pieces', label: 'More Piece Lessons', summary: 'Practice with the knight, queen, king, and pawn.' },
    { id: 'special-moves', label: 'Special Moves', summary: 'Practice castling, promotion, and en passant.' },
    { id: 'check-lesson', label: 'Check, Mate & Stalemate', summary: 'Spot when a king is in danger and when a game ends.' },
  ] },
  { label: 'Tactics', items: [
    { id: 'tactics-lessons', label: 'Basic Tactics', summary: 'Practice forks, pins, skewers, and back-rank checkmates.' },
  ] },
  { label: 'Openings and endgames', items: [
    { id: 'opening-principles', label: 'Opening Principles', summary: 'Develop pieces, control the center, and prepare to castle.' },
    { id: 'rook-mate-lesson', label: 'Rook and Queen Endgames', summary: 'Checkmate with your king and a rook or queen.' },
  ] },
] as const

export type Lesson = typeof lessonGroups[number]['items'][number]
const allLessons = lessonGroups.flatMap<Lesson>(({ items }) => items)

export const navigation: { label: Message; sections: Section[] }[] = [
  {
    label: 'workspace',
    sections: [
      overview,
      { id: 'games', label: 'My Games', icon: LibraryBig, summary: 'Import, find, and reopen games stored on this device.' },
      { id: 'analysis', label: 'Analysis Lab', icon: FlaskConical, summary: 'Play through games and explore positions on the board.' },
      { id: 'coach', label: 'Coach', icon: Sparkles, summary: 'Explore a position with guided questions and a practice board.' },
    ],
  },
  {
    label: 'trainingGroup',
    sections: [
      lessons,
      { id: 'replay', label: 'Mistake Replay', icon: History, summary: 'Revisit verified mistakes from completed games.' },
      { id: 'training', label: 'Daily Training', icon: CalendarCheck, summary: 'Practice selected styles from your completed games.' },
      { id: 'play', label: 'Play vs AI', icon: Swords, summary: 'Play offline against Stockfish.' },
      { id: 'openings', label: 'Openings', icon: BookOpen, summary: 'Study opening ideas and practice your repertoire.' },
    ],
  },
  {
    label: 'manage',
    sections: [
      { id: 'profile', label: 'Player Profile', icon: UserRound, summary: 'Find recurring weaknesses in your completed games.' },
      { id: 'statistics', label: 'Statistics', icon: ChartNoAxesCombined, summary: 'Track results, ratings and Stockfish-reviewed moves.' },
      settings,
    ],
  },
]

export function currentRoute() {
  const [id, game, ply] = window.location.hash.slice(1).split('/')
  const lesson = allLessons.find((item) => item.id === (id === lessons.id ? game : id))
  const section = id === welcome.id ? welcome : lesson ? lessons
    : navigation.flatMap((group) => group.sections).find((section) => section.id === id) ?? overview
  const candidate = /^\d+$/.test(game ?? '') ? Number(game) : 0
  const gameId = section.id === 'analysis' && Number.isSafeInteger(candidate) && candidate > 0 ? candidate : undefined
  const cursor = /^\d+$/.test(ply ?? '') ? Number(ply) : 0
  const gamePly = gameId && Number.isSafeInteger(cursor) ? cursor : 0
  const settingsSection = section.id === 'settings' ? settingsSections.find((area) => area === game) ?? 'general' : 'general'
  return { section, gameId, gamePly, settingsSection, lesson }
}
