export const workspaceThemes = ['graphite', 'midnight', 'light'] as const
export const boardThemes = ['violet', 'walnut', 'slate', 'jade'] as const

export type Preferences = {
  workspace: typeof workspaceThemes[number]
  board: typeof boardThemes[number]
  coordinates: boolean
  animations: boolean
  premove: boolean
  visualTeaching: boolean
}

export const defaultPreferences: Preferences = {
  workspace: 'graphite', board: 'violet', coordinates: true, animations: true, premove: false, visualTeaching: true,
}

export const preferencesKey = 'chess-nexus.preferences.v1'

export function parsePreferences(saved: string | null): Preferences {
  try {
    const data = JSON.parse(saved ?? '{}') as Partial<Preferences> | null
    if (!data) return { ...defaultPreferences }
    return {
      workspace: workspaceThemes.includes(data.workspace!) ? data.workspace! : defaultPreferences.workspace,
      board: boardThemes.includes(data.board!) ? data.board! : defaultPreferences.board,
      coordinates: typeof data.coordinates === 'boolean' ? data.coordinates : defaultPreferences.coordinates,
      animations: typeof data.animations === 'boolean' ? data.animations : defaultPreferences.animations,
      premove: typeof data.premove === 'boolean' ? data.premove : defaultPreferences.premove,
      visualTeaching: typeof data.visualTeaching === 'boolean' ? data.visualTeaching : defaultPreferences.visualTeaching,
    }
  } catch {
    return { ...defaultPreferences }
  }
}
