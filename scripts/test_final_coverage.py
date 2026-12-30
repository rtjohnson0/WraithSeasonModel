import unittest
from final_coverage import missing


class Coverage(unittest.TestCase):
    def test_final_teams(self):
        day = '2026-12-29'
        forecasts = [{'date':day,'game_id':1}]*3
        game = dict(id=1,date=day,status='Final',home_team_id=2,visitor_team_id=3,
                    home_team_score=101,visitor_team_score=90)
        home = dict(game=game,team={'id':2},pts=0,reb=0,ast=0,fg3m=0,blk=0)
        away = dict(home,team={'id':3})
        self.assertEqual(missing(forecasts,[home,away],day),[])
        for bad in (home,dict(away,pts=None),dict(away,period=1),
                    dict(away,game=dict(game,status='In Progress')),
                    dict(away,game=dict(game,date='2026-12-28'))):
            self.assertEqual(missing(forecasts,[home,bad],day),[1])
        self.assertEqual(missing([],[],day),[])
