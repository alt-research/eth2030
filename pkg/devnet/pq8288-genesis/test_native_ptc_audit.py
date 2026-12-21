import copy
import unittest

import native_ptc_audit as ptc
import verify


class NativePTCAuditTests(unittest.TestCase):
    def test_statement_binds_root_slot_and_both_vote_flags(self):
        original = {'beacon_block_root':'0x'+'12'*32,'slot':'42',
                    'payload_present':True,'blob_data_available':False}
        roots = {ptc.message_root(original)}
        for name,value in [('beacon_block_root','0x'+'13'*32),('slot','43'),
                           ('payload_present',False),('blob_data_available',True)]:
            changed = copy.deepcopy(original);changed[name]=value
            root = ptc.message_root(changed)
            self.assertEqual(len(root),32)
            self.assertNotIn(root,roots)
            roots.add(root)

    def test_statement_rejects_non_boolean_flags_and_out_of_range_slots(self):
        original = {'beacon_block_root':'0x'+'12'*32,'slot':'42',
                    'payload_present':True,'blob_data_available':False}
        for name,value in [('payload_present','false'),('blob_data_available',0),
                           ('slot',str(1<<64)),('slot','-1'),('beacon_block_root','0x12')]:
            changed = copy.deepcopy(original);changed[name]=value
            with self.assertRaises(ValueError):ptc.message_root(changed)

    def test_authentication_facts_keep_zero_leaf_distinct_from_empty_signature(self):
        raw = bytes(1555)+b'\x01'
        summary = {'family':'leanXMSS SDK0.22','bytes':1556,'empty':False,'leaf':0,
                   'hash':'0x'+verify.digest(raw).hex()}
        self.assertEqual(ptc.check_authentication(summary,raw),0)
        for key,value in [('family','BLS'),('bytes',2404),('empty',True),('leaf',1),('hash','0x'+'00'*32)]:
            changed = dict(summary);changed[key]=value
            with self.assertRaises(ValueError):ptc.check_authentication(changed,raw)
        with self.assertRaises(ValueError):ptc.check_authentication(summary,bytes(1556))


if __name__ == '__main__':
    unittest.main()
