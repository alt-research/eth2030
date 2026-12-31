import copy
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import t4_batch as batch


class BatchTests(unittest.TestCase):
    def events(self, mode):
        logs = []
        for d in range(4):
            a = 100+2*d
            b = a if mode in ("paired","shared") else a+1
            lane = int(b == a)
            lines = [f"lane|{a}|0|leaf", f"lane|{b}|{lane}|leaf"]*18
            lines.extend([f"lane|{a}|0|other"]*(3 if d == 0 else 2))
            if mode in ("tables","shared"):
                count = len(lines)*5
                lines.append(f"table|{a}|20|5|build")
                if mode == "shared":
                    lines.append(f"table|{a}|20|5|other")
                lines.extend([f"table|{a}|20|5|own"]*(count-1-int(mode == "shared")))
            logs.append("\n".join(lines))
        return logs

    def test_mode_evidence(self):
        for mode in batch.MODES:
            logs = self.events(mode)
            cards = batch.report(mode, logs)
            for other in batch.MODES:
                if mode != other:
                    with self.assertRaises(ValueError):
                        batch.check(other, cards)
            wrong = copy.deepcopy(cards)
            wrong[0]["leaf"] -= 1
            with self.assertRaises(ValueError):
                batch.check(mode,wrong)
            with self.assertRaises(ValueError):
                batch.report(mode, logs[:3]+[logs[0]])
            if mode in ("shared", "tables"):
                cards[0]["builds"] += 1
                with self.assertRaises(ValueError):
                    batch.check(mode, cards)

    def test_ambiguous_evidence(self):
        for extra in ("lane|100|2|leaf","table|999|20|5|own","table|100|3|6|own",
                      "table|100|20|5|unknown","lane|100|0|other"):
            logs = self.events("shared")
            logs[0] += "\n"+extra
            with self.assertRaises(ValueError):
                batch.report("shared", logs)

    def test_private_socket_and_explicit_opt_in(self):
        with tempfile.TemporaryDirectory() as tmp, patch.dict(os.environ, clear=True):
            batch.configure("shared",tmp,0)
            self.assertEqual(os.environ["T4_PAIR"], str(Path(tmp)/"card0.sock"))
            self.assertEqual(os.environ["T4_TABLES"], "1")
            batch.configure("control",tmp,0)
            self.assertNotIn("T4_PAIR", os.environ)
            self.assertEqual(os.environ["T4_TABLES"], "0")
            Path(tmp).chmod(0o755)
            with self.assertRaises(ValueError):
                batch.configure("paired",tmp,1)

    def test_checked_control(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/"control.json"
            path.write_bytes(b"{}")
            with self.assertRaisesRegex(ValueError, "qualified"):
                batch.reference(path, [], [])

    def test_two_paired_helpers(self):
        from t4_timeline import peer_links
        links = peer_links(True)
        self.assertEqual(len(set(k for k, _ in links)), 4)
        for i,(local,remote) in enumerate(links):
            self.assertEqual(links[i^1], (remote,local))

    def test_only_fixed_root_neighbor_accounts_for_extra_encodes(self):
        logs = self.events("shared")
        logs[2] += "\ntable|104|22|4|other"
        with self.assertRaises(ValueError):
            batch.report("shared", logs)
        batch.report("shared", logs, openings=1)
        with self.assertRaises(ValueError):
            batch.report("shared", logs, openings=2)
        logs[1],logs[2] = logs[2],logs[1]
        with self.assertRaises(ValueError):
            batch.report("shared", logs, openings=1)
