import unittest

from plugin import convert


class TestConvert(unittest.TestCase):
    def test_conversion(self):
        self.assertEqual(convert(b"sample"), b"sample")
        with self.assertRaises(ValueError):
            convert(b"")
