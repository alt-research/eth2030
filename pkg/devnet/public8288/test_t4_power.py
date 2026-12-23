from copy import deepcopy
import unittest

import t4_power as power
from t4_power_receipt import validate_samples, weighted
from t4_workload import configure, SERVICE_OPTIONS


def row():
    card = {name:[[0,x],[1000000,x]] for name,x in zip(("mw","busy","mhz","cap"),(55000,66,1350,1))}
    return dict(window_us=[0,1000000,2000000],leaf_s=1.,root_s=1.,cards=[deepcopy(card) for _ in range(4)],
                offsets_ms=[300]*4,root=dict(start_ns=1000000000,elapsed_ns=999000000),
                leaves=[dict(gpu=d,lane=1,start_ns=300000000,elapsed_ns=100000000*(d+1)) for d in range(4)])


class PowerTests(unittest.TestCase):
    def test_pins_and_teardown(self):
        self.assertFalse(SERVICE_OPTIONS.keys() & power.OPTIONS.keys())
        env = {"T4_FIVE":"1","T4_ROOT_ONLY":"1","T4_ROWS":"18"}
        configure(env,"tuned")
        self.assertEqual(env["T4_ROWS"],"16")
        self.assertEqual(set(env),{"T4_TRIM","T4_GROUPS","T4_ROWS","T4_PLAN","T4_BULK","T4_CHILD_LOOP","T4_CARRY"})
        configure(env,"tight")
        self.assertEqual(env["T4_ROWS"],"14")
        configure(env,"control")
        self.assertFalse(env)

    def test_pacing(self):
        self.assertEqual(power.delays("cap",300,None),[300]*4)
        self.assertEqual(power.delays("fixed",180,row()),[180]*4)
        self.assertEqual(power.delays("balance",300,row()),[360,330,270,210])
        s = row()
        self.assertEqual(power.delays("cap",300,s),[300,270,240,210])
        s["cards"][3]["cap"][0][1] = 0
        self.assertEqual(power.delays("cap",300,s)[3],120)
        s["cards"][3]["mw"][0][1] = 63000
        self.assertEqual(power.delays("cap",300,s)[3],210)
        with self.assertRaises(ValueError):
            power.delays("unregistered",300,s)

    def test_phase_coverage(self):
        self.assertEqual(power.profile(row())["root"][3]["cap"],1)
        for seq in ([], [[0,1]], [[1,0],[1,1],[1000000,1]],
                    [[0,0],[2000000,1]], [[0,2],[1500000,0]]):
            bad = row()
            bad["cards"][0]["cap"] = seq
            with self.assertRaises(ValueError):
                power.profile(bad)
        with self.assertRaises(ValueError):
            power.profile(dict(row(),root_s=1.2))

    def test_intervals(self):
        validate_samples([row()],"fixed",300)
        for bad in (dict(row(),offsets_ms=[180]*4),dict(row(),root=dict(start_ns=0,elapsed_ns=50))):
            with self.assertRaises(ValueError):
                validate_samples([bad],"fixed",300)
        with self.assertRaises(ValueError):
            validate_samples([row(),row()],"fixed",300)
        self.assertEqual(weighted([[0,0],[2,10],[10,100]],0,10),9)
        with self.assertRaises(ValueError):
            weighted([],0,10)

    def test_refuse_wrong_limit(self):
        from unittest.mock import Mock,patch
        lib = Mock()
        lib.nvmlInit_v2.return_value = 0
        lib.nvmlDeviceGetHandleByIndex_v2.return_value = 0
        lib.nvmlDeviceGetPowerManagementLimit.return_value = 0
        lib.nvmlShutdown.return_value = 0
        with patch.object(power.c,"CDLL",return_value=lib):
            with self.assertRaisesRegex(ValueError,"70 W"):
                power.Samples()
        lib.nvmlShutdown.assert_called_once()

    def test_ring_overlap_and_errors(self):
        from unittest.mock import Mock
        def fill(device,kind,start,typ,n,buffer):
            typ._obj.value = 1
            n._obj.value = 2
            buffer[0][0],buffer[0][1] = 123,(1<<40) | (50+kind)
            buffer[1][0],buffer[1][1] = 456,55+kind
            return 0
        obj = object.__new__(power.Samples)
        obj.lib = Mock()
        obj.lib.nvmlDeviceGetSamples.side_effect = fill
        card = {"mw":{},"busy":{}}
        obj.drain(None,card)
        obj.drain(None,card)
        self.assertEqual(card,{"mw":{123:50,456:55},"busy":{123:51,456:56}})
        obj.lib.nvmlDeviceGetSamples.side_effect = None
        obj.lib.nvmlDeviceGetSamples.return_value = 6
        obj.drain(None,card)
        self.assertEqual(len(card["mw"]),2)
        obj.lib.nvmlDeviceGetSamples.return_value = 2
        with self.assertRaises(RuntimeError):
            obj.drain(None,card)
