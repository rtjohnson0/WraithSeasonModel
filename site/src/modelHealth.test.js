import test from 'node:test'
import assert from 'node:assert/strict'
import {boardFreshness,trainingStatus} from './modelHealth.js'
const now=Date.parse('2026-12-15T18:00:00Z')
test('source deployment cannot make old captures fresh',()=>{
 assert.equal(boardFreshness({primaryBoardDate:'2026-12-14',primaryCapturedAt:'2026-12-14T18:00:00Z',checkedAt:new Date(now).toISOString()},now).label,'Previous slate')
 assert.equal(boardFreshness({primaryBoardDate:'2026-12-15',primaryCapturedAt:'2026-12-15T17:20:00Z'},now).state,'old')
 assert.equal(boardFreshness({primaryBoardDate:'2026-12-15',primaryCapturedAt:'2026-12-15T17:50:00Z'},now).state,'recent')
 assert.equal(boardFreshness({generatedAt:new Date(now).toISOString()},now).state,'unknown')
})
test('training status requires a verified dated recipe',()=>{
 assert.equal(trainingStatus({v3PlanStatus:'verified'},now),'Not verified')
 assert.equal(trainingStatus({v3PlanStatus:'verified',v3TrainedBefore:'2026-12-14',v3PlanAsOf:'2026-12-15T17:00:00Z',checkedAt:'2026-12-15T17:30:00Z'},now),'Recipe verified at export')
})

test('suspended or previous-day recipe never appears active',()=>{
 const h={v3PlanStatus:'verified',v3TrainedBefore:'2026-12-13',v3PlanAsOf:'2026-12-14T17:00:00Z',checkedAt:'2026-12-14T20:00:00Z'}
 assert.equal(trainingStatus(h,now),'Verification outdated')
 assert.equal(trainingStatus({...h,v3PlanStatus:'suspended'},now),'All repair methods suspended')
})
