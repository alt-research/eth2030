import unittest

import t4_stream as stream
from t4_stream_receipt import PHASES, root_phases
from t4_workload import configure, SERVICE_OPTIONS


class StreamingTests(unittest.TestCase):
    def test_off_by_default(self):
        self.assertFalse(stream.OPTIONS.keys() & SERVICE_OPTIONS.keys())
        env={}
        configure(env,"stream")
        self.assertEqual(set(env),{"T4_PREPARE","T4_EARLY_SUMS","T4_PLAN","T4_BULK","T4_CHILD_LOOP","T4_CARRY"})
        configure(env,"witness")
        self.assertNotIn("T4_EARLY_SUMS",env)
        configure(env,"serial")
        self.assertNotIn("T4_PREPARE",env)
        configure(env,"control")
        self.assertEqual(env,{})

    def test_first_finished_not_first_by_index(self):
        lines=["prepared_child|0|15|45","prepared_child|0|2|85","early|222|2","prepared|16|16",
               "prepared_child|1|2|22","early|222|1","prepared|16|16"]
        events=[dict(accepted=2,before_barrier=1),dict(accepted=1,before_barrier=1)]
        data=stream.trace("\n".join(lines),events,"stream",2)
        self.assertEqual(data["preparation_us"],[130,22])
        self.assertEqual(data["hits"],[2,1])
        for invalid in ([lines[0]]+lines,lines[:-1],lines[1:],lines[:2]+[lines[4]]+lines[2:],
                        lines[:3]+[lines[1]]+lines[3:],lines+["early|222|0"]):
            with self.assertRaises(ValueError):
                stream.trace("\n".join(invalid),events,"stream",2)
        for mode in ("serial","witness"):
            with self.assertRaises(ValueError):
                stream.trace("\n".join(lines),events,mode,2)

    def test_no_cross_batch_hit(self):
        self.assertEqual(stream.trace("prepared|16|0",[{}],"witness",0)["hits"],[])
        with self.assertRaises(ValueError):
            stream.trace("prepared|0|0",[dict(accepted=1)],"serial",0)
        with self.assertRaises(ValueError):
            stream.trace("early|91|0\nprepared|16|16",[dict(accepted=0,before_barrier=1)],"stream",12)

    def test_phase_window(self):
        rows=[dict(window_us=[0,100,500],root=dict(pid=7))]*2
        lines=["phase|7|Request|10|85"]
        lines.extend(f"phase|7|{name}|10|{130+i*20}" for i,name in enumerate(PHASES[:-1]))
        lines.append("phase|7|Request|250|360")
        stats=root_phases("\n".join(lines),rows)
        self.assertEqual(stats["warm_ms"]["before_execution"],.03)
        for bad in (lines[:-1],lines+[lines[1]],lines[:-1]+["phase|5|Request|250|360"]):
            with self.assertRaises(ValueError):
                root_phases("\n".join(bad),rows)
