export const onboardingKey = 'chess-nexus.onboarding.v1'
export const onboardingSteps = ['language', 'experience', 'stockfish', 'account', 'import', 'performance', 'model', 'lesson'] as const
export const experienceLevels = ['new', 'beginner', 'intermediate', 'advanced'] as const
export type ExperienceLevel = typeof experienceLevels[number]
export type OnboardingState = { step: number; complete: boolean; experience: ExperienceLevel }

export function readOnboarding(saved: string | null, returning: boolean): OnboardingState {
  const initial: OnboardingState = { step: 0, complete: returning, experience: 'new' }
  try {
    const value = JSON.parse(saved ?? 'null') as Partial<OnboardingState> | null
    if (!value) return initial
    return {
      step: typeof value.step === 'number' && Number.isInteger(value.step) && value.step >= 0 && value.step < onboardingSteps.length
        ? value.step : 0,
      complete: typeof value.complete === 'boolean' ? value.complete : initial.complete,
      experience: experienceLevels.find((level) => level === value.experience) ?? initial.experience,
    }
  } catch {
    return initial
  }
}
