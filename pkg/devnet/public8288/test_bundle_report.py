import unittest

from bundle_report import gpu_jobs


class ProofBinding(unittest.TestCase):
    def test_required_calls_and_replay(self):
        blocks = [dict(digest=str(i)) for i in range(4)]
        def line(i, uploaded=0):
            return (f"P0 aggregation timing success=true ops=AGG3 small_cpu=false remote_hit=false "
                    f"local_hit=false trees=5 uploaded={uploaded} proof_sha256={i}")
        for mode in (0, 1):
            lines = [line("probe")]*3
            for i in range(4):
                lines.extend([line("leaf", 0 if mode else 256)]*4+[line(i)])
            self.assertEqual(gpu_jobs(lines, blocks, mode), [5]*23)
            with self.assertRaises(ValueError):
                gpu_jobs(lines, blocks, 1-mode)
            for bad in (lines[:-1], lines+[line(3)], lines[:-1]+[line("wrong")],
                        [lines[0].replace("trees=5", "trees=0")]+lines[1:],
                        [lines[0].replace("local_hit=false", "local_hit=true")]+lines[1:]):
                with self.assertRaises(ValueError):
                    gpu_jobs(bad, blocks, mode)

    def test_offer_timings_require_the_logged_inventory(self):
        from bundle_report import offer_timings
        data = dict(warm_us=10, preparation=[dict(leaf_us=[1, 2, 3, 4], root_us=5,
                    offer_to_ready_s=6, bundle_sha256=str(i)) for i in range(4)], blocks=[dict(wait=10)]*4)
        lines = ["three GPU readiness us 10"]
        for i in range(4):
            lines.extend([f"bundle GPU {i} [1, 2, 3, 4] 5 6", f"bundle {i} {i}"])
        offer_timings(lines, data)
        for bad in (lines[1:], lines[:-1], lines[:-1]+["bundle 3 4"],
                    lines[:-2]+["bundle GPU 3 [1, 2, 2, 4] 5 6", lines[-1]]):
            with self.assertRaises(ValueError):
                offer_timings(bad, data)

    def test_extended_open_loop_charges_queueing(self):
        from bundle_report import offer_timings
        rows = [dict(leaf_us=[1, 2, 3, 4], root_us=5, service_us=4000000,
                     offer_to_ready_s=5, bundle_sha256=str(i)) for i in range(8)]
        data = dict(warm_us=10, preparation=rows, blocks=[dict(wait=10)]*8)
        lines = ["three GPU readiness us 10"]
        for i in range(8):
            lines.extend([f"cold service us {i} 4000000", f"bundle GPU {i} [1, 2, 3, 4] 5 5", f"bundle {i} {i}"])
        offer_timings(lines, data)
        for bad in (lines[:-3], lines[:1]+lines[2:], lines+lines[1:2]):
            with self.assertRaises(ValueError):
                offer_timings(bad, data)
        rows[-1]["offer_to_ready_s"] = 5.001
        lines[-2] += ".001"
        with self.assertRaisesRegex(ValueError, "late cold"):
            offer_timings(lines, data)

    def test_candidate_and_persistence_binding(self):
        from bundle_report import execution_timings
        blocks = [dict(number=i, hash=str(i), producer=1+i%2) for i in range(4)]
        lines = ["P1 candidate schedule pool=1024 kept=1024 fallback=false"]*2
        lines.extend(f"P0 staged block timing blockNumber={i} blockHash={i} persist_us=30" for i in range(4))
        lines.extend(["public bundle verification read_verify_us=500 fifo_us=0"]*4)
        self.assertEqual(execution_timings(lines, blocks, 1)["persist_us"], [30]*4)
        install = "public bundle install lock_us=2 stage_us=12 journal_us=6 added=1008"
        handoff = "public bundle handoff elapsed_us=20"
        trace = [install, handoff]*4
        report = execution_timings(lines+trace, blocks, 1)
        self.assertEqual(report["install"][3]["added"], 1008)
        self.assertEqual(report["fifo_us"], [0]*4)
        for broken in (trace[:-1], trace[1:], trace+[install],
                       [install.replace("1008", "1025")]+trace[1:],
                       trace[:-1]+[handoff.replace("20", "19")]):
            with self.assertRaises(ValueError):
                execution_timings(lines+broken, blocks, 1)
        for bad in (lines[1:], lines[:-1], lines+[lines[2]], lines[:2]+lines[3:],
                    [lines[0].replace("kept=1024", "kept=512")]+lines[1:]):
            with self.assertRaises(ValueError):
                execution_timings(bad, blocks, 2)

    def test_two_modes_same_build_fresh_validators(self):
        from bundle_report import pair
        from cuda_service import AGGREGATE_SPEED, POLICY_HASHES, POLICY_WORKER
        import json
        from pathlib import Path
        import tempfile
        from unittest.mock import patch

        hashes = dict.fromkeys(("el", "workload", "lighthouse", "lcli", "profile.json", "v6.proof"), "fixture")
        hashes.update(POLICY_HASHES)
        with tempfile.TemporaryDirectory() as temp, patch("bundle_report.gpu_samples", return_value={}):
            dirs = [Path(temp)/str(i) for i in range(2)]
            for i, directory in enumerate(dirs):
                directory.mkdir()
                row = dict(mode=i, source="EL", service=AGGREGATE_SPEED, cuda_worker=POLICY_WORKER,
                           sha256=hashes, blocks=[dict(wait=10, count=1024)]*4, offsets=[1, 5, 9, 13], genesis_time=3,
                           genesis_validators_root=i, signing=dict(validator_fingerprints=list(range(i*32, (i+1)*32))))
                (directory/"summary.json").write_text(json.dumps(row))
            self.assertEqual([r["mode"] for r in pair(reversed(dirs))["runs"]], [0, 1])
            for changed in (dict(blocks=row["blocks"]*2, offsets=list(range(8))),
                            dict(mode=0), dict(source="other"), dict(sha256=dict(hashes, el="different")),
                            dict(signing=dict(validator_fingerprints=list(range(31, 63))))):
                (dirs[1]/"summary.json").write_text(json.dumps(dict(row, **changed)))
                with self.assertRaises(ValueError):
                    pair(dirs)

    def test_margins_use_slowest_observation_per_clock(self):
        from bundle_report import margins
        trial = dict(blocks=[dict(wait=11, peer_wait=12, aggregate_us=1),
                             dict(wait=12, peer_wait=11, aggregate_us=45)],
                     preparation=[dict(offer_to_ready_s=5), dict(offer_to_ready_s=4)],
                     admissions_us=[[1, 2], [7_499_999, 3]])
        self.assertEqual(margins(trial), dict(admission=1, preparation=0, builder=4_999_955,
                                             dual=0, peer=0))
        # Historical captures retain their original overrun.
        trial["preparation"][0]["offer_to_ready_s"] = 5.25
        self.assertEqual(margins(trial)["preparation"], -250_000)
        for other in ([7_500_001, 1], [0, 1], [1], []):
            with self.assertRaises(ValueError):
                margins(dict(trial, admissions_us=[[1, 2], other]))

    def test_full_block_genesis_identity(self):
        import tempfile
        from pathlib import Path
        from bundle_report import check_genesis, sha
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            net = root/"network"
            net.mkdir()
            state = net/"genesis.ssz"
            state.write_bytes((123).to_bytes(8, "little")+bytes([1])*32)
            config = net/"config.yaml"
            config.write_text("test")
            el = root/"genesis.json"
            el.write_text('{"gasLimit":"0x3938700"}')
            setup = dict(genesis_time=123, genesis_validators_root="0x"+"01"*32,
                         sha256={p.name: sha(p) for p in (state, config, el)})
            check_genesis(root, setup)
            for changed in (dict(genesis_time=124), dict(genesis_validators_root="0x"+"02"*32)):
                with self.assertRaises(ValueError):
                    check_genesis(root, dict(setup, **changed))
            el.write_text('{"gasLimit":"0x1c9c380"}')
            for _ in range(2):
                with self.assertRaises(ValueError):
                    check_genesis(root, setup)
                setup["sha256"][el.name] = sha(el)

    def test_wait_is_bound_to_both_els_log(self):
        from bundle_report import check_observations
        result = dict(blocks=[dict(number=i, count=1024, wait=11.5) for i in range(4)])
        lines = [f"both ELs {i} 1024 11.5" for i in range(4)]
        check_observations(lines, result)
        for bad in (lines[:-1], lines[::-1], lines[:-1]+["both ELs 3 1024 13.4"]):
            with self.assertRaises(ValueError):
                check_observations(bad, result)
