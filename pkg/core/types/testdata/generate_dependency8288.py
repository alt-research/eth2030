"""Independent CC0 EIP7188434f vectors; never invokes the Go implementation."""
import json,pathlib
import rlp
from Crypto.Hash import keccak

def h(b):return keccak.new(digest_bits=256,data=b).digest()
rows=[]
for n in [1,2,16,17,256]:
 data=(bytes(31)+b'\x10'+bytes(32)+b'\x42'*32)*n
 frames=[[5,0,b'',[3000*n,0],0,data],[1,3,b'',[10000,0],0,b'']]
 wire=b'\x06'+rlp.encode([1337,0,b'\x11'*20,frames,[10**12,1],[]])
 sig=h(wire)
 base=12000+475*2+30000*n
 intrinsic=base+4*sum(1 if b==0 else 4 for b in data)
 floor=base+64*len(data)
 rows.append(dict(declarations=n,wire='0x'+wire.hex(),signing_hash='0x'+sig.hex(),transaction_hash='0x'+h(b'\x06'+rlp.encode([sig,h(b'')])).hex(),intrinsic=intrinsic,floor=floor,reservation=max(intrinsic+3000*n+10000,floor),distinct_dependencies=1))
# A replacement keyed envelope with no mode-3 proof and a long zero ASSERT
# distinguishes normal calldata pricing from the historical mode-4 proof rule.
data=bytes(31)+b'\x10'+bytes(32)+b'\x42'*32
frames=[[5,0,b'',[3000,0],0,data],[1,3,b'',[10000,0],0,b''],[4,0,b'',[1000,0],0,bytes(80)]]
keys=[1,257];seq=3
wire=b'\x06'+rlp.encode([1337,keys,seq,b'\x11'*20,frames,[10**12,1],[]])
sig=h(wire);nonce_data=rlp.encode(keys)+rlp.encode(seq)
base=12000+475*3+30000+12100*len(keys)
calldata=b''.join(f[5] for f in frames)+nonce_data
intrinsic=base+4*sum(1 if b==0 else 4 for b in calldata)
floor=base+64*len(calldata)
rows.append(dict(declarations=1,keyed=True,wire='0x'+wire.hex(),signing_hash='0x'+sig.hex(),transaction_hash='0x'+h(b'\x06'+rlp.encode([sig,h(b'')])).hex(),intrinsic=intrinsic,floor=floor,reservation=max(intrinsic+14000,floor),distinct_dependencies=1))
out=pathlib.Path(__file__).with_name('dependency8288-independent.json');out.write_text(json.dumps({'spec':'7188434ff8a816c192663fb8b150ae344ad52fa3','cases':rows},indent=2)+'\n')
