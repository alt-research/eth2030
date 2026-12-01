#!/usr/bin/env python3
"""Private PROOF experiment adapter; never imported by the native node."""
import hegota_feature_genesis as wrapper
BASE_SELECT=wrapper.select_genesis
PROFILES=("proof-immediate","proof-deferred")
def select_genesis(original,profile):
    if profile not in PROFILES:raise ValueError('unknown PROOF profile')
    cfg=original['config']
    if any(cfg.get(k) is not None for k in ('proof12714Time','proof12714Verifiers','eip8298DeferredTime')):raise ValueError('preselected experiment')
    result=BASE_SELECT(original,'base');config=result['config']
    timestamp=next(config[k] for k in ('bogotaTime','hegotaTime','hogotaTime') if config.get(k) is not None)
    config['proof12714Time']=timestamp
    config['proof12714Verifiers']={'secp256k1':'0x'+'00'*18+'1001','p256':'0x'+'00'*18+'1002','leansphincs':'0x'+'00'*18+'1003'}
    config['eip8298Time']=timestamp
    if profile=='proof-deferred':config['eip8298DeferredTime']=timestamp
    return result
def install():
    # BASE_SELECT reads the original module globals; preserve its base profile.
    wrapper.PROFILES=tuple(dict.fromkeys((*wrapper.PROFILES,*PROFILES)))
    wrapper.select_genesis=select_genesis

if __name__=='__main__':
    install()
    raise SystemExit(wrapper.main())
