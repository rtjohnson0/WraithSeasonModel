import test from 'node:test'
import assert from 'node:assert/strict'
import {heatmapRows} from './heatmapData.js'
test('heatmap counts only resolved decisions and preserves zero actuals',()=>{const entry={team:'A',player:'P',player_id:1,stat:'points',prob:.65};const rows=[{entry,result:'WIN',actual:0},{entry,result:'LOSS',actual:3},{entry,result:'PENDING'},{entry,result:'WIN'}];assert.deepEqual(heatmapRows(rows)[0].cells.points,{n:2,wins:1});assert.equal(heatmapRows(rows,'probability')[0].name,'60–70%')})
