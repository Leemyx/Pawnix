import {
  BookOpen, CalendarCheck, ChartNoAxesCombined, Eye, FlaskConical, History,
  LayoutGrid, LibraryBig, Settings, Sparkles, Swords, UserRound,
  type LucideIcon,
} from 'lucide-react'
import type { Message } from './localization'

export type Section = {
  id: Message
  label: string
  icon: LucideIcon
  summary?: Message
  planned?: string
}

export const overview: Section = { id: 'overview', label: 'Overview', icon: LayoutGrid }
export const settings: Section = { id: 'settings', label: 'Settings', icon: Settings }
const welcome: Section = { id: 'welcome', label: 'Get started', icon: Sparkles }
const replay: Section = { id: 'replay', label: 'Mistake Replay', icon: History, summary: 'replaySummary' }
export const settingsSections = ['general', 'analysis', 'engines', 'coach', 'storage'] as const

const lessons: Section = { id: 'lessons', label: 'Lessons', icon: BookOpen, summary: 'lessonsSummary' }

export const lessonGroups = [
  { label: 'lessonBoardGroupTitle', items: [
    { id: 'coordinates', label: 'lessonCoordinatesTitle', summary: 'lessonCoordinatesTitleSummary' },
    { id: 'rook', label: 'lessonRookTitle', summary: 'lessonRookTitleSummary' },
    { id: 'bishop', label: 'lessonBishopTitle', summary: 'lessonBishopTitleSummary' },
    { id: 'pieces', label: 'lessonPiecesTitle', summary: 'lessonPiecesTitleSummary' },
    { id: 'special-moves', label: 'lessonSpecialTitle', summary: 'lessonSpecialTitleSummary' },
    { id: 'check-lesson', label: 'lessonCheckTitle', summary: 'lessonCheckTitleSummary' },
  ] },
  { label: 'lessonTacticsGroupTitle', items: [
    { id: 'tactics-lessons', label: 'lessonTacticsTitle', summary: 'lessonTacticsTitleSummary' },
  ] },
  { label: 'lessonOpeningGroupTitle', items: [
    { id: 'opening-principles', label: 'lessonOpeningTitle', summary: 'lessonOpeningTitleSummary' },
    { id: 'rook-mate-lesson', label: 'lessonEndgamesTitle', summary: 'lessonEndgamesTitleSummary' },
  ] },
] as const

export type Lesson = typeof lessonGroups[number]['items'][number]
const allLessons = lessonGroups.flatMap<Lesson>(({ items }) => items)

export const navigation: { label: Message; sections: Section[] }[] = [
  {
    label: 'workspace',
    sections: [
      overview,
      { id: 'games', label: 'My Games', icon: LibraryBig, summary: 'gamesSummary' },
      { id: 'analysis', label: 'Analysis Lab', icon: FlaskConical, summary: 'analysisSummary' },
      { id: 'coach', label: 'Coach', icon: Sparkles, summary: 'coachSummary' },
    ],
  },
  {
    label: 'trainingGroup',
    sections: [
      lessons,
      { id: 'awareness', label: 'Board Awareness Coach', icon: Eye, summary: 'awarenessSummary' },
      replay,
      { id: 'training', label: 'Daily Training', icon: CalendarCheck, summary: 'trainingSummary' },
      { id: 'play', label: 'Play vs AI', icon: Swords, summary: 'playSummary' },
      { id: 'openings', label: 'Openings', icon: BookOpen, summary: 'openingsSummary' },
    ],
  },
  {
    label: 'manage',
    sections: [
      { id: 'profile', label: 'Player Profile', icon: UserRound, summary: 'profileSummary' },
      { id: 'statistics', label: 'Statistics', icon: ChartNoAxesCombined, summary: 'statisticsSummary' },
      settings,
    ],
  },
]

export function currentRoute() {
  const [id, game, ply] = window.location.hash.slice(1).split('/')
  const lesson = allLessons.find((item) => item.id === (id === lessons.id ? game : id))
  const section = id === welcome.id ? welcome : id === replay.id ? replay : lesson ? lessons
    : navigation.flatMap((group) => group.sections).find((section) => section.id === id) ?? overview
  const candidate = /^\d+$/.test(game ?? '') ? Number(game) : 0
  const gameId = section.id === 'analysis' && Number.isSafeInteger(candidate) && candidate > 0 ? candidate : undefined
  const cursor = /^\d+$/.test(ply ?? '') ? Number(ply) : 0
  const gamePly = gameId && Number.isSafeInteger(cursor) ? cursor : 0
  const settingsSection = section.id === 'settings' ? settingsSections.find((area) => area === game) ?? 'general' : 'general'
  return { section, gameId, gamePly, settingsSection, lesson }
}
