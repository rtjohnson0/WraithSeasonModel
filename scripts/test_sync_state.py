import json
import os
import subprocess
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
from sync_state import merge_jsonl, sync, is_input, merge_result_audit, is_state, MODEL_BUNDLE


def run(cwd, *args):
    return subprocess.run(['git', *args], cwd=cwd, check=True, text=True,
                          stdout=subprocess.PIPE, stderr=subprocess.PIPE).stdout.strip()


def line(pid, **kwargs):
    return json.dumps(dict(date='2026-11-10', game_id=9, player_id=pid,
                           stat='points', side='OVER', book='dk', line=20.5, **kwargs))+'\n'


class MergeTests(unittest.TestCase):
    def test_new_model_records_and_calibration_are_retained(self):
        for name in ('v2_gamepicklog.jsonl','v2_gamesettled.jsonl','v2_rotation_strictlog.jsonl','v2_rotation_strictsettled.jsonl','gamecal_research.json'):
            self.assertTrue(is_state('data/'+name),name)
        self.assertIn('data/gamecal_research.json',MODEL_BUNDLE)

    def test_concurrent_result_audits_keep_both_corrections(self):
        older = dict(at='2026-11-10T17:00:00Z', checked=1, history=[dict(id='a', newResult='LOSS')])
        newer = dict(at='2026-11-10T18:00:00Z', checked=2, history=[dict(id='b', newResult='REVIEW')])
        result = json.loads(merge_result_audit(json.dumps(older), json.dumps(newer)))
        self.assertEqual(result['checked'], 2)
        self.assertEqual({r['id'] for r in result['history']}, {'a','b'})

    def test_input_identity_and_latest_local_correction(self):
        name = 'data/stats_2026.jsonl'
        a = dict(player={'id': 7}, game={'id': 1}, pts=10)
        fixed = dict(a, pts=12)
        b = dict(player={'id': 8}, game={'id': 1}, pts=20)
        text = lambda rows: ''.join(json.dumps(r)+'\n' for r in rows)
        result = [json.loads(x) for x in merge_jsonl(name, text([a]),
                  text([a, fixed, b]), text([a])).splitlines()]
        self.assertEqual({r['player']['id']: r['pts'] for r in result}, {7:12,8:20})
        # A partial advanced-stat row cannot replace the full-game row.
        result = merge_jsonl('data/advanced_2026.jsonl', '',
                 text([dict(a, period=0), dict(a, period=1)]), '')
        self.assertEqual(len(result.splitlines()), 2)
        self.assertFalse(is_input('data/.env'))
        self.assertFalse(is_input('scripts/private.jsonl'))
        with self.assertRaises(ValueError):
            merge_jsonl(name, '', '{"pts":1}\n', '')


    def test_input_correction_prefers_newer_download_across_branches(self):
        original = dict(player={'id':7}, game={'id':9}, reb=1)
        fresh = dict(original, reb=13, _stats_fetched_at='2026-11-10T18:00:00Z')
        stale = dict(original, reb=2, _stats_fetched_at='2026-11-10T17:00:00Z')
        text = lambda r: json.dumps(r)+'\n'
        result = json.loads(merge_jsonl('data/stats_2026.jsonl',text(original),text(fresh),text(stale)))
        self.assertEqual(result['reb'],13)
        result = json.loads(merge_jsonl('data/stats_2026.jsonl','',text(fresh)+text(stale),''))
        self.assertEqual(result['reb'],13)

    def test_newer_final_actual_survives_concurrent_older_result(self):
        base = line(7, result='WIN', actual=1)
        fresh = line(7, result='LOSS', actual=13, source_fetched_at='2026-11-10T18:00:00Z')
        stale = line(7, result='WIN', actual=1, source_fetched_at='2026-11-10T17:00:00Z')
        result = json.loads(merge_jsonl('data/settled.jsonl', base, fresh, stale))
        self.assertEqual((result['result'], result['actual']), ('LOSS',13))
        review = line(7, result='REVIEW', actual=0, source_fetched_at='2026-11-10T19:00:00Z')
        result = json.loads(merge_jsonl('data/settled.jsonl', base, fresh, review))
        self.assertEqual(result['result'],'REVIEW')

    def test_game_challenger_keeps_first_question_and_latest_matching_final(self):
        first=dict(date='2026-11-19',game_id=9,market='spread',at='2026-11-19T18:00:00Z',side='BOS',line=-3.5,book='a')
        later=dict(first,at='2026-11-19T19:00:00Z',side='NYK',line=-4.5,book='b')
        text=lambda r:json.dumps(r)+'\n'
        result=merge_jsonl('data/gamepace_picklog.jsonl','',text(later),text(first))
        self.assertEqual(json.loads(result)['at'],first['at'])
        old=dict(first,result='WIN',sourceAt='2026-11-20T06:00:00Z')
        new=dict(first,result='LOSS',sourceAt='2026-11-20T07:00:00Z')
        result=merge_jsonl('data/gamepace_settled.jsonl','',text(new),text(old))
        self.assertEqual(json.loads(result)['result'],'LOSS')
        wrong=dict(later,result='WIN',sourceAt='2026-11-20T08:00:00Z')
        result=merge_jsonl('data/gamepace_settled.jsonl','',text(wrong),text(new))
        self.assertEqual(json.loads(result)['at'],first['at'])

    def test_union_and_remote_correction(self):
        base = line(1, result='LOSS')
        ours = base + line(2)
        theirs = line(1, result='WIN') + line(3)
        rows = [json.loads(x) for x in merge_jsonl('data/settled.jsonl',base,ours,theirs).splitlines()]
        self.assertEqual(len(rows),3)
        self.assertEqual(rows[0]['result'],'WIN')

    def test_deletion_is_not_resurrected(self):
        base=line(1)
        self.assertEqual(merge_jsonl('data/picklog.jsonl',base,base,''),'')
        self.assertEqual(merge_jsonl('data/picklog.jsonl',base,'',base),'')
        self.assertEqual(merge_jsonl('data/picklog.jsonl',base,base.replace('20.5','21.5'),''),
                         line(1).replace('20.5','21.5').replace(' ',''))

    def test_bad_json_stops_resolution(self):
        with self.assertRaises(json.JSONDecodeError):
            merge_jsonl('data/picklog.jsonl','','<<<<<<< conflict\n','')

    def test_real_remote_updates_and_rejected_push(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp); remote=root/'remote.git';bot=root/'bot';user=root/'user'
            run(root,'init','--bare',str(remote))
            run(root,'clone',str(remote),str(bot))
            run(bot,'checkout','-b','main')
            for repo in [bot]:
                run(repo,'config','user.email','test@example.invalid');run(repo,'config','user.name','Test')
            (bot/'data').mkdir();(bot/'README.md').write_text('base\n')
            (bot/'data/picklog.jsonl').write_text(line(1))
            (bot/'data/model_tail.json').write_text('{"version":5,"bundle":"base"}\n')
            (bot/'data/calibration_tail.json').write_text('{"config":"tail-base"}\n')
            (bot/'data/model.json').write_text('{"version":3}\n')
            (bot/'data/calibration.json').write_text('{"config":"old"}\n')
            stat = lambda pid, pts: json.dumps(dict(player={'id':pid}, game={'id':9}, pts=pts))+'\n'
            (bot/'data/stats_2026.jsonl').write_text(stat(1,10))
            (bot/'data/board.json').write_text(json.dumps(dict(at='2026-11-10T17:00:00Z', plays=[])))
            (bot/'data/more.json').write_text(json.dumps(dict(at='2026-11-10T17:00:00Z')))
            run(bot,'add','.');run(bot,'commit','-m','base');run(bot,'push','-u','origin','main')
            run(root,'clone','-b','main',str(remote),str(user))
            run(user,'config','user.email','test@example.invalid');run(user,'config','user.name','Test')
            (user/'data/picklog.jsonl').write_text(line(1)+line(3))
            (user/'README.md').write_text('new source\n')
            (user/'data/more.json').write_text(json.dumps(dict(at='2026-11-10T17:30:00Z')))
            (user/'data/stats_2026.jsonl').write_text(stat(1,12)+stat(3,30))
            (user/'data/model_tail.json').write_text('{"version":5,"bundle":"new"}\n')
            (user/'data/model.json').write_text('{"version":4}\n')
            (user/'data/calibration.json').write_text('{"config":"new"}\n')
            run(user,'add','.');run(user,'commit','-m','upstream');run(user,'push')
            (bot/'data/picklog.jsonl').write_text(line(1)+line(2))
            (bot/'data/board.json').write_text(json.dumps(dict(at='2026-11-10T18:00:00Z', plays=[dict(player='Saved pick')])))
            (bot/'data/more.json').write_text(json.dumps(dict(at='2026-11-10T18:00:00Z', combos=[dict(player='Saved combo')])))
            (bot/'data/calibration.json').write_text('{"config":"concurrent-old-model"}\n')
            (bot/'data/calibration_tail.json').write_text('{"config":"concurrent-tail"}\n')
            (bot/'data/stats_2026.jsonl').write_text(stat(1,11)+stat(2,20))
            (bot/'data/stats_2027.jsonl').write_text(stat(4,40))
            # Reject once, as a protected branch race/transient push failure would.
            hook=remote/'hooks/pre-receive'
            hook.write_text('#!/bin/sh\nif [ ! -f rejected-once ]; then touch rejected-once; exit 1; fi\nexit 0\n')
            hook.chmod(0o755)
            previous=Path.cwd()
            try:
                os.chdir(bot)
                sync('main','generated',attempts=3,delay=0)
            finally:
                os.chdir(previous)
            self.assertEqual((bot/'README.md').read_text(),'new source\n')
            self.assertEqual(json.loads((bot/'data/board.json').read_text())['at'], '2026-11-10T18:00:00Z')
            self.assertEqual(json.loads((bot/'data/more.json').read_text())['combos'][0]['player'], 'Saved combo')
            records=[json.loads(x) for x in (bot/'data/picklog.jsonl').read_text().splitlines()]
            self.assertEqual({r['player_id'] for r in records},{1,2,3})
            self.assertEqual(json.loads((bot/'data/calibration.json').read_text())['config'],'new')
            self.assertEqual(json.loads((bot/'data/model_tail.json').read_text())['bundle'],'new')
            self.assertEqual(json.loads((bot/'data/calibration_tail.json').read_text())['config'],'tail-base')
            stats=[json.loads(x) for x in (bot/'data/stats_2026.jsonl').read_text().splitlines()]
            self.assertEqual({r['player']['id']:r['pts'] for r in stats},{1:12,2:20,3:30})
            self.assertEqual(run(bot,'diff','--name-only'),'')
            self.assertEqual(run(bot,'ls-files','--','data/stats_2027.jsonl'),'')
            self.assertEqual(run(bot,'rev-parse','HEAD'),run(bot,'rev-parse','origin/main'))
            self.assertFalse(run(bot,'diff','--name-only','--diff-filter=U'))


if __name__=='__main__':unittest.main()

class V3MergeTests(unittest.TestCase):
    def test_v3_ledgers_are_retained_and_first_direction_cannot_change(self):
        for f in ('v3_forecasts.jsonl','v3_settled.jsonl','v3_gamepicklog.jsonl','v3_gamesettled.jsonl','v3_gameboard.json'):
            self.assertTrue(is_state('data/'+f),f)
        earlier=dict(policy='v3-opportunity-v1',date='2026-12-10',game_id=1,player_id=1,stat='points',side='UNDER',line=20.5,book='a',logged_at='2026-12-10T18:00:00Z')
        later=dict(earlier,side='OVER',line=19.5,book='b',logged_at='2026-12-10T19:00:00Z')
        text=lambda r:json.dumps(r)+'\n'
        rows=[json.loads(x) for x in merge_jsonl('data/v3_forecasts.jsonl','',text(later),text(earlier)).splitlines()]
        self.assertEqual(len(rows),1)
        self.assertEqual(rows[0],earlier)

    def test_v3_final_correction_preserves_forecast(self):
        a=dict(policy='v3-opportunity-v1',date='2026-12-10',game_id=1,player_id=1,stat='points',logged_at='2026-12-10T18:00:00Z',grade=dict(source_fetched_at='2026-12-11T03:00:00Z',result='LOSS'))
        b=dict(a,grade=dict(source_fetched_at='2026-12-11T04:00:00Z',result='WIN'))
        text=lambda r:json.dumps(r)+'\n'
        got=json.loads(merge_jsonl('data/v3_settled.jsonl','',text(a),text(b)))
        self.assertEqual(got,b)

    def test_v3_subsecond_capture_order_uses_time_not_string_order(self):
        a=dict(policy='v3-opportunity-v1',date='2026-12-10',game_id=1,player_id=1,stat='points',logged_at='2026-12-10T18:00:00Z')
        b=dict(a,logged_at='2026-12-10T18:00:00.100Z',side='OVER')
        text=lambda r:json.dumps(r)+'\n'
        got=json.loads(merge_jsonl('data/v3_forecasts.jsonl','',text(a),text(b)))
        self.assertEqual(got,a)

class JointRevisionMergeTests(unittest.TestCase):
    def test_joint_ledgers_preserve_first_forecast_and_latest_verified_grade(self):
        for name in ('v3_joint_forecasts.jsonl','v3_joint_settled.jsonl','v3_production_forecasts.jsonl','v3_production_settled.jsonl'):
            self.assertTrue(is_state('data/'+name))
        a=dict(policy='v3-opportunity-v1',date='2026-12-10',game_id=1,player_id=1,stat='points',logged_at='2026-12-10T18:00:00Z',side='OVER')
        b=dict(a,logged_at='2026-12-10T19:00:00Z',side='UNDER')
        text=lambda x:json.dumps(x)+'\n'
        got=json.loads(merge_jsonl('data/v3_joint_forecasts.jsonl','',text(b),text(a)))
        self.assertEqual(got,a)
        first=dict(a,grade=dict(source_fetched_at='2026-12-11T03:00:00Z',result='LOSS'))
        corrected=dict(a,grade=dict(source_fetched_at='2026-12-11T04:00:00Z',result='WIN'))
        got=json.loads(merge_jsonl('data/v3_joint_settled.jsonl','',text(first),text(corrected)))
        self.assertEqual(got,corrected)

class ProductionRevisionMergeTests(unittest.TestCase):
    def test_repaired_first_question_and_final_correction_survive_merge(self):
        text=lambda x: json.dumps(x)+'\n'
        a=dict(policy='v3-opportunity-v1',date='2026-12-15',game_id=7,player_id=1,stat='assists',side='OVER',logged_at='2026-12-15T18:00:00Z')
        later=dict(a,side='UNDER',logged_at='2026-12-15T18:30:00Z')
        self.assertEqual(json.loads(merge_jsonl('data/v3_production_forecasts.jsonl','',text(later),text(a))),a)
        old=dict(a,grade=dict(source_fetched_at='2026-12-16T04:00:00Z',result='WIN'))
        corrected=dict(a,grade=dict(source_fetched_at='2026-12-16T05:00:00Z',result='LOSS'))
        self.assertEqual(json.loads(merge_jsonl('data/v3_production_settled.jsonl','',text(old),text(corrected))),corrected)
        for name in ('v3_production.json','v3_production_model.json'):
            self.assertTrue(is_state('data/'+name))

    def test_production_shard_preserves_first_capture_and_latest_grade(self):
        text = lambda r: json.dumps(r) + "\n"
        a = dict(policy="v3-opportunity-v1", date="2026-12-20", game_id=7, player_id=1,
                 stat="points", side="OVER", logged_at="2026-12-20T16:00:00Z")
        later = dict(a, side="UNDER", logged_at="2026-12-20T17:00:00Z")
        path = "data/ledger_shards/v3_production_forecasts/2026-12-20.jsonl"
        self.assertEqual(json.loads(merge_jsonl(path, "", text(later), text(a))), a)
        old = dict(a, grade=dict(source_fetched_at="2026-12-21T03:00:00Z", result="WIN"))
        corrected = dict(a, grade=dict(source_fetched_at="2026-12-21T04:00:00Z", result="LOSS"))
        path = "data/ledger_shards/v3_production_settled/2026-12-20.jsonl"
        self.assertEqual(json.loads(merge_jsonl(path, "", text(old), text(corrected))), corrected)

class PushDiagnosticsTests(unittest.TestCase):
    def test_safe_diagnostics(self):
        from sync_state import safe_push_error
        self.assertEqual(safe_push_error("remote: GH001: Large files detected"), "GitHub GH001 large file rejection")
        self.assertEqual(safe_push_error("remote: GH013: rules"), "GitHub GH013 repository rules rejection")
        self.assertEqual(safe_push_error("https://token@example.invalid"), "unclassified remote rejection")

    def test_blob_limit(self):
        from sync_state import check_blob_sizes
        with tempfile.TemporaryDirectory() as tmp:
            p = Path(tmp)/"ledger.jsonl"
            p.write_text("123456")
            with patch("sync_state.MAX_GIT_BLOB", 5):
                with self.assertRaisesRegex(RuntimeError, "blob limit"):
                    check_blob_sizes([p])

class ShardedLedgerSyncTests(unittest.TestCase):
    def test_migrate_and_sync_again_without_oversized_legacy_file(self):
        from ledger_storage import hydrate
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            remote, bot = root/"remote.git", root/"bot"
            run(root, "init", "--bare", str(remote))
            run(root, "clone", str(remote), str(bot))
            run(bot, "checkout", "-b", "main")
            run(bot, "config", "user.email", "test@example.invalid")
            run(bot, "config", "user.name", "Test")
            (bot/"data").mkdir()
            ledger = bot/"data/v2_guardedlog.jsonl"
            ledger.write_text(line(1))
            run(bot, "add", ".")
            run(bot, "commit", "-m", "legacy history")
            run(bot, "push", "-u", "origin", "main")
            previous = Path.cwd()
            try:
                os.chdir(bot)
                with ledger.open("a") as out:
                    out.write(line(2))
                sync("main", "partition", delay=0)
                self.assertEqual(len(ledger.read_text().splitlines()), 2)
                self.assertEqual(run(bot,"ls-files","--","data/v2_guardedlog.jsonl"), "")
                self.assertIn("2026-11-10.jsonl", run(bot,"ls-files","--","data/ledger_shards"))
                with ledger.open("a") as out:
                    out.write(line(3))
                sync("main", "append", delay=0)
                self.assertEqual({json.loads(x)["player_id"] for x in ledger.read_text().splitlines()}, {1,2,3})
                self.assertEqual(run(bot,"rev-parse","HEAD"),run(bot,"rev-parse","origin/main"))
            finally:
                os.chdir(previous)
