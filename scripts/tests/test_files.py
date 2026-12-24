import os
import tempfile
import unittest

from coslib.adapter.request import MAX_BYTES, read_request
from coslib.adapter.rules import Rules
from coslib.errors import CosError


class RulesTest(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.folder = os.path.join(folder.name, "state")

    def test_the_text_is_kept_in_a_file_and_the_path_comes_back(self):
        path = Rules(self.folder, {"ask": "be kind"}).path("ask")
        with open(path) as f:
            self.assertEqual(f.read(), "be kind")

    def test_a_changed_text_replaces_the_file_and_the_same_one_leaves_it_alone(self):
        path = Rules(self.folder, {"ask": "one"}).path("ask")
        first = os.stat(path).st_ino
        Rules(self.folder, {"ask": "one"}).path("ask")
        self.assertEqual(os.stat(path).st_ino, first)
        Rules(self.folder, {"ask": "two"}).path("ask")
        with open(path) as f:
            self.assertEqual(f.read(), "two")


class ReadRequest(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = os.path.realpath(folder.name) + "/claude/"
        self.pad = self.root + "s/1/scratchpad/"
        os.makedirs(self.pad)

    def write(self, data, path=None):
        path = path or self.pad + "request.md"
        with open(path, "wb") as f:
            f.write(data)
        return path

    def refused(self, path, why):
        with self.assertRaisesRegex(CosError, why):
            read_request(path, self.root)

    def test_the_request_is_read_as_written(self):
        path = self.write('왜 "$HOME"?\n\n  둘째 줄\n\n'.encode())
        self.assertEqual(read_request(path, self.root), '왜 "$HOME"?\n\n  둘째 줄')

    def test_a_missing_file_is_refused(self):
        self.refused(self.pad + "none.md", "No such file")

    def test_a_file_outside_a_scratchpad_is_refused(self):
        self.refused(self.write(b"x", self.root + "x"), "is not in a scratchpad")
        self.refused("/etc/hosts", "is not in a scratchpad")

    def test_a_symlink_is_refused(self):
        os.symlink("/etc/hosts", self.pad + "link")
        self.refused(self.pad + "link", "symbolic link|symlink")

    def test_a_folder_behind_a_symlink_is_refused(self):
        os.symlink("/etc", self.pad + "folder")
        self.refused(self.pad + "folder/hosts", "is not in a scratchpad")

    def test_what_is_no_plain_text_is_refused(self):
        self.refused(self.pad, "is not a regular file")
        self.refused(self.write(b"x" * (MAX_BYTES + 1)), "bytes")
        self.refused(self.write(b"\xff\xfe"), "is not UTF-8")
        self.refused(self.write(b"\n\n"), "is empty")
        self.refused(self.write(b"a\0b"), "contains NUL")
