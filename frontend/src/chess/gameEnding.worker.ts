import { gameEnding } from './gameEnding'

self.onmessage = ({ data }: MessageEvent<{ id: number; pgn: string; plies: number }>) => {
  const ending = gameEnding(data.pgn, data.plies)
  self.postMessage({ id: data.id, ending })
}
