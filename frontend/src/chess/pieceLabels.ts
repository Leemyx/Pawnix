export const boardPieceNames = {
  w: { p: 'boardWhitePawn', n: 'boardWhiteKnight', b: 'boardWhiteBishop', r: 'boardWhiteRook', q: 'boardWhiteQueen', k: 'boardWhiteKing' },
  b: { p: 'boardBlackPawn', n: 'boardBlackKnight', b: 'boardBlackBishop', r: 'boardBlackRook', q: 'boardBlackQueen', k: 'boardBlackKing' },
} as const

export const promotionNames = { q: 'promotionQueen', r: 'promotionRook', b: 'promotionBishop', n: 'promotionKnight' } as const
