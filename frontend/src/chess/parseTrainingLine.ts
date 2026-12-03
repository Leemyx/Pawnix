import { replaySAN } from './study.ts'

export function trainingContinuation(fen: string, solution: string, line: readonly string[]) {
  if (line.length < 3) return
  return replaySAN(fen, solution, line)
}
