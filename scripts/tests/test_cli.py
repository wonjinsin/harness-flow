import unittest

from coslib.cli import split_options
from coslib.errors import CosError


class SplitOptions(unittest.TestCase):
    def test_options_are_read_at_the_end_only(self):
        self.assertEqual(split_options(["api", "f", "t", "--effort", "max"]), (["api", "f", "t"], ["--effort", "max"]))
        self.assertEqual(
            split_options(["api", "t", "--model", "opus", "--effort", "low"]),
            (["api", "t"], ["--model", "opus", "--effort", "low"]),
        )

    def test_a_title_that_looks_like_an_option_is_still_a_title(self):
        for args in (["api", "f", "--model"], ["api", "--model", "opus", "f"], ["api", "f", "use --model opus"]):
            self.assertEqual(split_options(args), (args, []))

    def test_a_model_or_effort_outside_the_list_is_refused(self):
        for option in (["--model", "gpt"], ["--effort", "extreme"]):
            with self.assertRaisesRegex(CosError, "takes one of"):
                split_options(["api", "f", "t"] + option)
