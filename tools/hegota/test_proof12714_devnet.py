import copy
import unittest
import run_proof12714_devnet as suite
class ProofDevnetControls(unittest.TestCase):
 def fixture(self):
  signed={'case':'store','transaction':'tx','value':42}
  receipt={'transactionHash':'tx','blockHash':'block','type':'0x6','payer':'sender','status':'0x1','gasUsed':'0x100','logs':[{}],'frameResults':[{'status':'0x1','gasUsed':'0xc1c'},{'status':'0x1'},{'status':'0x1'}]}
  read={'receipt':receipt,'block':{'hash':'block','transactions':['tx'],'baseFeePerGas':'0x1'},'payer':'sender','nonces':[0,1],'balances':[1000000000000,1000000000000-256*1000000001],'storage':[0,42]}
  return signed,read
 def test_actual_dimensions_and_fee_are_required(self):
  signed,read=self.fixture();suite.validate(read,signed,{})
  for mutate in [lambda r:r['receipt']['frameResults'].pop(),lambda r:r['receipt']['frameResults'][0].update(gasUsed='0xc1b'),lambda r:r['receipt'].update(logs=[]),lambda r:r.update(nonces=[0,0]),lambda r:r.update(storage=[0,0]),lambda r:r.update(balances=[1,1]),lambda r:r['block'].update(transactions=[]),lambda r:r['receipt'].update(blockHash='foreign')]:
   bad=copy.deepcopy(read);mutate(bad)
   with self.assertRaises((ValueError,KeyError)):suite.validate(bad,signed,{})
 def test_private_profiles_are_not_public_release(self):
  self.assertEqual(suite.PROFILES,('proof-immediate','proof-deferred'))
  self.assertIn('p256',suite.POSITIVE);self.assertIn('lean-kat',suite.POSITIVE);self.assertIn('lean-invalid',suite.NEGATIVE)
 def test_failed_or_incomplete_campaign_cannot_pass(self):
  for evidence in [{'result':'fail','enclave_removed':True},{'result':'pass','enclave_removed':False}]:
   with self.assertRaises(ValueError):suite.admit(evidence,{},[],'source',{})
