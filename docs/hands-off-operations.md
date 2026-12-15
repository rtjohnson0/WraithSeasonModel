# Hands-off operations

Daily at 09:17 Eastern downloads completed games, grades and attempts the validated V3 refresh. Pregame checks are scheduled at :07 and :37 from 11 AM through 11 PM Eastern, using cached inputs and new injury/price captures. GitHub schedules are best-effort and API quota or delayed workflows can affect actual freshness. No fresh quote means no fresh recommendation.

Public halftime polls now run every five minutes in the broad game window, including afternoon games. The small existing verified halftime report goes to a dedicated public live-feed branch rather than rebuilding/deploying Pages. The browser checks it each minute while In-Game is open. A newer empty report clears old live rows; stale data is not presented as live. This avoids overwriting the current pregame board with a separate Pages deployment. The live tracker remains market-implied / original-pick progress, not a calibrated in-game model. Protected Whop delivery does not access this public feed; a separate authorized private feed is required.

The current V3 model training gate and historical records remain unchanged. A successful source-only deploy is not proof of training; the next full Daily must be verified via its receipt. No automatic accuracy guarantee.
