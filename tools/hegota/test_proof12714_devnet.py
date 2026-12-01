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

 def test_readiness_requires_both_nonoptimistic_heze_heads(self):
  good={'version':'heze','execution_optimistic':False}
  self.assertTrue(suite.native_ready([good,good]))
  for heads in [[],[good],[good,{'version':'gloas','execution_optimistic':False}],[good,{'version':'heze','execution_optimistic':True}],[good,{'version':'heze'}]]:
   self.assertFalse(suite.native_ready(heads))

 def test_actual_genesis_entrypoint_preserves_base_selector(self):
  import importlib.util,json,os,sys,tempfile
  from pathlib import Path
  from unittest import mock
  scripts=suite.ROOT/'pkg/devnet/kurtosis/scripts'
  original=suite.feature.genesis
  spec=importlib.util.spec_from_file_location('proof_wrapper_regression',scripts/'hegota_proof_genesis.py');module=importlib.util.module_from_spec(spec)
  with mock.patch.dict(sys.modules,{'hegota_feature_genesis':original}):spec.loader.exec_module(module)
  for profile in ('proof-immediate','proof-deferred'):
   with tempfile.TemporaryDirectory() as d:
    path=Path(d)/'genesis.json';raw={'config':{'chainId':3151908,'bogotaTime':0},'alloc':{}};path.write_text(json.dumps(raw));observed=[]
    def invoke(_proxy,arguments):
     selected=Path(next(a.split('=',1)[1] for a in arguments if a.startswith('--override.genesis=')));observed.append(json.loads(selected.read_text()));return 0
    with mock.patch.object(original,'PROFILES',original.PROFILES),mock.patch.object(original,'select_genesis',original.select_genesis),mock.patch.object(original,'invoke_proxy',side_effect=invoke),mock.patch.object(sys,'argv',['geth','--override.genesis='+str(path)]),mock.patch.dict(os.environ,{'ETH2030_QUALIFICATION_PROFILE':profile}):
     module.install();self.assertEqual(original.main(),0)
    self.assertEqual(json.loads(path.read_text()),raw)
    cfg=observed[0]['config'];self.assertEqual(cfg['proof12714Time'],0);self.assertEqual(cfg['eip8298Time'],0);self.assertEqual(cfg.get('eip8298DeferredTime'),0 if profile=='proof-deferred' else None)
