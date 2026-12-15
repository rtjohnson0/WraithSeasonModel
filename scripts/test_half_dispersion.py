import unittest
from half_dispersion import study
class TestDispersion(unittest.TestCase):
    def test_empty(self):self.assertEqual(study([]),{})
