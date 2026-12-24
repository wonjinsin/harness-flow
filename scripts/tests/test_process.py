import unittest

from coslib.adapter.process import run
from coslib.errors import CosError


class Run(unittest.TestCase):
    def test_a_program_that_hangs_is_given_up(self):
        with self.assertRaisesRegex(CosError, "sleep gave no answer in 0.05 seconds"):
            run(["sleep", "5"], 0.05)

    def test_a_missing_program_is_named(self):
        with self.assertRaisesRegex(CosError, "no-such-program is not installed"):
            run(["no-such-program"], 1)

    def test_a_failure_says_why(self):
        with self.assertRaisesRegex(CosError, "^sh: bad luck$"):
            run(["sh", "-c", "echo 'bad  luck' >&2; echo more >&2; exit 3"], 1)

    def test_a_failure_without_a_word_tells_its_code(self):
        with self.assertRaisesRegex(CosError, "^sh: exit 3$"):
            run(["sh", "-c", "exit 3"], 1)
