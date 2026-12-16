import test from 'node:test'
import assert from 'node:assert/strict'
import {filterHistory} from './playerFilters.js'
test('filter before window, and rest gaps use unfiltered appearances',()=>{const rows=[{date:'2026-12-15',minutes:12,opp:'A'},{date:'2026-12-14',minutes:30,opp:'B'},{date:'2026-12-12',minutes:32,opp:'A'}];assert.equal(filterHistory(rows,{minMinutes:20,windowSize:'1'})[0].date,'2026-12-14');assert.equal(filterHistory(rows,{rest:'2',opponent:'B'}).length,1);assert.equal(filterHistory(rows,{rest:'1'}).length,1);assert.equal(filterHistory(rows,{from:'2026-12-14'}).length,2)})
