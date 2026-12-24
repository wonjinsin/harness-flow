"""Rules are too long for a command line that herdr types into a shell, so Claude reads them from a file."""
import os

from coslib.adapter.files import read_file, replace_file


class Rules:
    def __init__(self, folder, texts):
        self.folder = folder
        self.texts = texts

    def path(self, kind):
        path = os.path.join(self.folder, "%s-rules.txt" % kind)
        if read_file(path) != self.texts[kind]:
            replace_file(path, self.texts[kind])
        return path
