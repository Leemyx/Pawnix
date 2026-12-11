import { languages, type Language } from './localization.ts'

export const workspaceThemes = ['graphite', 'midnight', 'light'] as const
export const boardThemes = ['violet', 'walnut', 'slate', 'jade'] as const
export const pieceThemes = ['kaneo', 'chessnut'] as const
export const awarenessLevels = [1, 2, 3, 4, 5] as const

export type Preferences = {
  language: Language
  workspace: typeof workspaceThemes[number]
  board: typeof boardThemes[number]
  pieceTheme: typeof pieceThemes[number]
  coordinates: boolean
  animations: boolean
  liveClassifications: boolean
  premove: boolean
  visualTeaching: boolean
  awarenessMaximum: typeof awarenessLevels[number]
  awarenessHighlight: boolean
  moveClassifications: boolean
  boardClassifications: boolean
  historyClassifications: boolean
  classificationAnimations: boolean
  classificationAnimationMode: "off" | "minimal" | "full"
}

export const defaultPreferences: Preferences = {
  language: 'en', liveClassifications: false,
  workspace: 'graphite', board: 'violet', pieceTheme: 'kaneo', coordinates: true, animations: true, premove: false, visualTeaching: true,
  moveClassifications: true, boardClassifications: true, historyClassifications: true,
  awarenessMaximum: 4, awarenessHighlight: true,
  classificationAnimations: true, classificationAnimationMode: "full",
}

export const preferencesKey = 'chess-nexus.preferences.v1'

export function parsePreferences(saved: string | null): Preferences {
  try {
    const data = JSON.parse(saved ?? '{}') as Partial<Preferences> | null
    if (!data) return { ...defaultPreferences }
    return {
      language: languages.includes(data.language!) ? data.language! : defaultPreferences.language,
      workspace: workspaceThemes.includes(data.workspace!) ? data.workspace! : defaultPreferences.workspace,
      board: boardThemes.includes(data.board!) ? data.board! : defaultPreferences.board,
      pieceTheme: pieceThemes.includes(data.pieceTheme!) ? data.pieceTheme! : defaultPreferences.pieceTheme,
      coordinates: typeof data.coordinates === 'boolean' ? data.coordinates : defaultPreferences.coordinates,
      animations: typeof data.animations === 'boolean' ? data.animations : defaultPreferences.animations,
      liveClassifications: data.liveClassifications === true,
      premove: typeof data.premove === 'boolean' ? data.premove : defaultPreferences.premove,
      visualTeaching: typeof data.visualTeaching === 'boolean' ? data.visualTeaching : defaultPreferences.visualTeaching,
      awarenessMaximum: awarenessLevels.find((level) => level === data.awarenessMaximum) ?? defaultPreferences.awarenessMaximum,
      awarenessHighlight: typeof data.awarenessHighlight === 'boolean' ? data.awarenessHighlight : defaultPreferences.awarenessHighlight,
      moveClassifications: typeof data.moveClassifications === 'boolean' ? data.moveClassifications : defaultPreferences.moveClassifications,
      boardClassifications: typeof data.boardClassifications === 'boolean' ? data.boardClassifications : defaultPreferences.boardClassifications,
      historyClassifications: typeof data.historyClassifications === 'boolean' ? data.historyClassifications : defaultPreferences.historyClassifications,
      classificationAnimationMode: data.classificationAnimationMode === 'minimal' || data.classificationAnimationMode === 'full' || data.classificationAnimationMode === 'off'
        ? data.classificationAnimationMode : data.classificationAnimations === false ? 'off' : 'full',
      classificationAnimations: typeof data.classificationAnimations === 'boolean' ? data.classificationAnimations : defaultPreferences.classificationAnimations,
    }
  } catch {
    return { ...defaultPreferences }
  }
}
