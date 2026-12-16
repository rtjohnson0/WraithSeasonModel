// A promotion changes presentation, not the historical identity of a forecast.
// Missing V2 data must never silently show V1 under the new model label.
export function primaryModel(site) {
  const v2 = site?.v2
  if (!v2?.board) return null
  const game = site.gameChallenger
  const currentGame = game?.policy === 'game-pace-v1' && game.date === v2.board.date ? game : null
  return {...site, modelLabel:'V2', board:v2.board, record:v2.record || {},
    archive:v2.archive, combos:v2.combos || {}, historicalCombos:v2.historicalCombos,
    gameMarkets:currentGame, gameRecord:(site.gameChallengerRecord || []).filter(r=>r.policy==='game-pace-v1'),
    gameChallenger:currentGame, lines:null, comboHealth:null}
}
export function resolvePage(hash) {
  const page=hash.replace(/^#\/?/,'')
  if(page==='home'||page==='') return 'home'
  if(page==='v2') return 'board'
  if(page==='lab') return 'v3'
  return ['board','combos','record','games','v3','v3-record','players','ingame','about'].includes(page)?page:'board'
}
