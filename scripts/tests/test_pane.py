import unittest

from coslib.domain.pane import Layout, Rect, emoji_of, free_slot, is_ours, new_label, seat_of, Pane, Tab

AREA = Rect(0, 0, 283, 58)


def layout(**rects):
    return Layout("w1", AREA, {pane: Rect(*rect) for pane, rect in rects.items()})


class FreeSlot(unittest.TestCase):
    def test_a_tab_fills_up_to_two_by_two(self):
        self.assertEqual(free_slot(layout(a=AREA), ""), ("a", "right"))
        self.assertEqual(free_slot(layout(a=(0, 0, 142, 58), b=(142, 0, 141, 58)), ""), ("a", "down"))
        three = layout(a=(0, 0, 142, 29), c=(0, 29, 142, 29), b=(142, 0, 141, 58))
        self.assertEqual(free_slot(three, ""), ("b", "down"))
        four = layout(a=(0, 0, 142, 29), c=(0, 29, 142, 29), b=(142, 0, 141, 29), d=(142, 29, 141, 29))
        self.assertIsNone(free_slot(four, ""))

    def test_the_tab_of_main_takes_no_other_session(self):
        self.assertIsNone(free_slot(layout(main=AREA), "main"))

    def test_a_tab_the_user_split_another_way_is_left_alone(self):
        thirds = layout(a=(0, 0, 283, 19), b=(0, 19, 100, 39), c=(100, 19, 183, 39))
        self.assertEqual(free_slot(thirds, ""), ("a", "right"))
        self.assertIsNone(free_slot(layout(a=(0, 0, 100, 29), b=(0, 29, 100, 29), c=(100, 0, 183, 20)), ""))


class Labels(unittest.TestCase):
    def test_a_new_tab_takes_a_number_that_no_tab_has(self):
        self.assertEqual(new_label(["1"]), "cos 2")
        self.assertEqual(new_label(["1", "cos 2", "cos 4"]), "cos 3")

    def test_only_tabs_named_by_cos_are_used(self):
        self.assertTrue(is_ours("cos 2"))
        self.assertFalse(is_ours("cost"))
        self.assertFalse(is_ours("notes"))


class Emoji(unittest.TestCase):
    def test_the_emoji_is_the_mark_herdr_shows(self):
        self.assertEqual(emoji_of("🚀 줄 수 세기"), "🚀")
        self.assertEqual(emoji_of("줄 수 세기"), "")
        self.assertEqual(emoji_of("3 files"), "")
        self.assertEqual(emoji_of(None), "")


class Seats(unittest.TestCase):
    def test_seats_read_the_main_tab_first_and_each_tab_row_by_row(self):
        tabs = {"t1": Tab("t1", "1", 1), "t2": Tab("t2", "cos 2", 2), "t3": Tab("t3", "main", 3)}
        home = Pane("m", "t3", "w1", "claude", "idle", "", "")

        def seat(tab, x, y, workspace="w1"):
            return seat_of(Pane("p", tab, workspace, "", "", "", ""), tabs[tab], Rect(x, y, 1, 1), home)

        in_order = [seat("t3", 0, 9), seat("t1", 0, 0), seat("t2", 5, 0), seat("t2", 0, 9), seat("t1", 0, 0, "w2")]
        self.assertEqual(sorted(reversed(in_order)), in_order)
