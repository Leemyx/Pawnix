export const languages = ['en', 'ro', 'ru'] as const
export type Language = typeof languages[number]

export const languageNames: Record<Language, string> = { en: 'English', ro: 'Română', ru: 'Русский' }

const english = {
  overview: 'Overview', games: 'My Games', analysis: 'Analysis Lab', coach: 'Coach',
  lessons: 'Lessons', replay: 'Mistake Replay', training: 'Daily Training', play: 'Play vs AI',
  openings: 'Openings', profile: 'Player Profile', statistics: 'Statistics', settings: 'Settings',
  workspace: 'Workspace', trainingGroup: 'Training', manage: 'Manage', language: 'Language',
  offlineWorkspace: 'Offline workspace', skipContent: 'Skip to content', mainNavigation: 'Main navigation',
  settingsCategories: 'Settings categories', general: 'General', engines: 'Engines', storage: 'Storage',
  analysisSettings: 'Analysis',
  welcome: 'Get started', setup: 'Setup', restartSetup: 'Restart setup', resumeSetup: 'Resume setup',
} as const
export type Message = keyof typeof english

export const catalogs: Record<Language, Partial<Record<Message, string>>> = {
  en: english,
  ro: {
    overview: 'Prezentare generală', games: 'Partidele mele', analysis: 'Laborator de analiză', coach: 'Antrenor',
    lessons: 'Lecții', replay: 'Reia greșelile', training: 'Antrenament zilnic', play: 'Joacă împotriva motorului',
    openings: 'Deschideri', profile: 'Profilul jucătorului', statistics: 'Statistici', settings: 'Setări',
    workspace: 'Spațiu de lucru', trainingGroup: 'Antrenament', manage: 'Administrare', language: 'Limbă',
    offlineWorkspace: 'Spațiu de lucru offline', skipContent: 'Sari la conținut', mainNavigation: 'Navigare principală',
    settingsCategories: 'Categorii de setări', general: 'General', engines: 'Motoare', storage: 'Stocare',
    analysisSettings: 'Analiză',
    welcome: 'Primii pași', setup: 'Configurare', restartSetup: 'Repornește configurarea', resumeSetup: 'Reia configurarea',
  },
  ru: {
    overview: 'Обзор', games: 'Мои партии', analysis: 'Анализ позиций', coach: 'Тренер',
    lessons: 'Уроки', replay: 'Разбор ошибок', training: 'Ежедневная тренировка', play: 'Игра с компьютером',
    openings: 'Дебюты', profile: 'Профиль игрока', statistics: 'Статистика', settings: 'Настройки',
    workspace: 'Рабочая область', trainingGroup: 'Тренировка', manage: 'Управление', language: 'Язык',
    offlineWorkspace: 'Автономная рабочая область', skipContent: 'Перейти к содержанию', mainNavigation: 'Основная навигация',
    settingsCategories: 'Категории настроек', general: 'Общие', engines: 'Движки', storage: 'Хранилище',
    analysisSettings: 'Анализ',
    welcome: 'Первые шаги', setup: 'Настройка', restartSetup: 'Начать настройку заново', resumeSetup: 'Продолжить настройку',
  },
}

export function message(language: Language, key: Message) {
  return catalogs[language]?.[key] ?? english[key]
}
