import unittest

from t4_stage_profile import requests


class PhaseTests(unittest.TestCase):
    def test_extract_and_check_boundaries(self):
        lines = ["phase|11|Commit|2|23", "phase|11|Keccak reduction|1|26", "phase|11|PCS open|1|27",
                 "phase|11|Request|10|30"]
        pid, items = requests(["ignored"]+lines*2)
        self.assertEqual((pid,len(items)), (11,2))
        self.assertEqual(items[0]["Commit"], (21000,23000))
        for invalid in (lines[1:], lines[:-1], lines+[lines[0]], [lines[0]]+lines,
                        lines[:-1]+["phase|11|Request|3|30"], lines[:-1]+["phase|12|Request|10|30"]):
            with self.assertRaises(ValueError):
                requests(invalid)

    def test_profile_joins_only_warm_intervals_of_owner(self):
        import json
        import sqlite3
        from pathlib import Path
        from tempfile import TemporaryDirectory
        from t4_stage_profile import profile, fingerprint
        with TemporaryDirectory() as tmp:
            path = Path(tmp)
            trace = path/"trial.sqlite"
            db = sqlite3.connect(trace)
            db.executescript("""
                CREATE TABLE TARGET_INFO_SESSION_START_TIME(utcEpochNs);
                INSERT INTO TARGET_INFO_SESSION_START_TIME VALUES(1000000);
                CREATE TABLE StringIds(id,value);
                INSERT INTO StringIds VALUES(1,'ntt6'),(2,'skip_sums');
                CREATE TABLE CUPTI_ACTIVITY_KIND_KERNEL(start,end,globalPid,shortName,registersPerThread,
                                                       staticSharedMemory,blockX,blockY);
                CREATE TABLE CUPTI_ACTIVITY_KIND_MEMCPY(start,end,globalPid,copyKind,bytes);
            """)
            lines = []
            samples = []
            for i in range(4):
                samples.append(dict(stage="root" if i >= 2 else "single",trial=i%2))
                base = i*1000
                for j, name in enumerate(("Commit","Keccak reduction","PCS open")):
                    start = (base+j*100)*1000
                    lines.append(f"phase|2|{name}|100|{base+j*100+1100}")
                    if i%2:
                        for pid in (2,3):
                            db.execute("INSERT INTO CUPTI_ACTIVITY_KIND_KERNEL VALUES(?,?,?,?,80,100,32,8)",
                                       (start,start+90000,pid<<24,1+j%2))
                            db.execute("INSERT INTO CUPTI_ACTIVITY_KIND_MEMCPY VALUES(?,?,?,?,?)",
                                       (start,start+1000,pid<<24,1,1024))
                lines.append(f"phase|2|Request|400|{base+1400}")
            db.commit()
            db.close()
            log = path/"packed.log"
            log.write_text("\n".join(lines))
            (path/"packed.json").write_text(json.dumps(dict(log=fingerprint(log),registry="trial",samples=samples)))
            result = profile(path, trace)
            self.assertEqual(result["median_kernel_ms"]["single/Keccak reduction"], {"skip_sums":0.09})
            self.assertEqual(result["median_transfers"]["root/Commit"], {"H2D_ms":0.001, "H2D_bytes":1024})
            self.assertEqual(result["kernel_busy_ms"], {"single":[0.27], "root":[0.27]})

    def test_clipped_union(self):
        from t4_stage_profile import busy_ns
        rows = [(0,15), (11,12), (13,17), (19,22), (25,100)]
        self.assertEqual(busy_ns(rows, 10, 20), 8)
        self.assertEqual(busy_ns(rows, 17, 19), 0)
