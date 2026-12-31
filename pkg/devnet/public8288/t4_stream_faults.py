"""Private LPW1 fault injection on previously signed RC3 captures."""
import argparse
from contextlib import ExitStack
from hashlib import sha256
import json
import os
from pathlib import Path
import socket
import struct
import subprocess
from tempfile import TemporaryDirectory

from gpu_compare import GUESTS
from t4_fresh import CPU
from t4_matrix import DONOR, fingerprint, placement, require, resident
from t4_peers import PROOFS, replay
from t4_stream import REGISTRY
from t4_workload import configure


def send(path, generation, index, frame, *, head_only=False, interrupt=False):
    with socket.socket(socket.AF_UNIX,socket.SOCK_STREAM) as sock:
        sock.settimeout(8)
        sock.connect(str(path))
        sock.sendall(struct.pack(">QII",generation,index,len(frame)))
        if interrupt:
            sock.sendall(frame[:31])
            return
        if not head_only:
            sock.sendall(frame)
        status = sock.recv(1)
        require(status in (b"\x00",b"\x01"), "no handoff response")
        return status == b"\x01"


def run(target, capture):
    root = target/"protocols-v6-policy"
    registry = root/"cuda-qualified.json"
    cpu = target/"protocols/6/cpu/profile-prover"
    binary = root/"6/cuda/profile-prover"
    build = json.loads(registry.read_bytes())["builds"]["6"]
    require(fingerprint(registry)==REGISTRY and fingerprint(cpu)==CPU
            and fingerprint(binary)==build["files"]["profile-prover"]
            and build["profile"]["guest"]==GUESTS["6"] and build["gpu_trees"]=={"v6_cuda":DONOR},
            "wrong setup")
    statement,body = replay(capture.read_bytes(),"root")
    start = len(statement)+4
    claim = 4+256*72
    width = claim+4+int.from_bytes(body[start+claim:start+claim+4],"big")
    child = body[start:start+width]
    changed = child[:-1]+bytes([child[-1]^1])
    with resident(cpu,"6") as verify:
        for attempt in range(2):
            with ExitStack() as stack:
                path = Path(stack.enter_context(TemporaryDirectory()))/"card3.sock"
                env = {k:v for k,v in os.environ.items() if not k.startswith(("T4_","LEANVM_"))}
                configure(env,"stream")
                env.update(placement(0,2,"auto")[1])
                env.update(T4_EARLY="1",T4_PAIR=str(path),T4_BATCH_STATS="1",T4_PACK_ROOT="1",
                           LEANVM_GPU="1",LEANVM_TIER="base",LEANVM_V6_CHILD_CHECKS="16")
                proc = stack.enter_context(subprocess.Popen([binary,"serve"],env=env,stdin=subprocess.PIPE,
                                                             stdout=subprocess.PIPE,stderr=subprocess.PIPE))
                stack.callback(proc.terminate)
                require(proc.stdout.readline(256).startswith(("LPW1 6 "+GUESTS["6"]+" ").encode()),"bad worker")
                channel = path.with_suffix(".early")

                def request(seq,frame,success=True):
                    proc.stdin.write(struct.pack(">4sII",b"AGG3",seq,len(frame))+frame)
                    proc.stdin.flush()
                    tag,number,trees,size = struct.unpack(">4sIII",proc.stdout.read(16))
                    require(number==seq,"wrong sequence")
                    if not success:
                        require((tag,trees,size)==(b"ERR1",0,0),"invalid child accepted")
                        return
                    require(tag==b"OKW1" and trees>0 and 0<size<=2<<20,"proof rejected")
                    proof = proc.stdout.read(size)
                    require(sha256(proof).hexdigest()==PROOFS["root"],"root changed")
                    verify(statement+proof)

                if not attempt:
                    require(not send(channel,1,0,child,head_only=True),"future generation accepted")
                    require(not send(channel,0,16,child,head_only=True),"invalid slot accepted")
                    send(channel,0,2,child,interrupt=True)
                    require(not send(channel,0,0,changed),"corrupt preparation accepted")
                    require(send(channel,0,0,child),"preparation failed")
                    require(not send(channel,0,0,child),"duplicate accepted")
                    require(send(channel,0,1,child),"setup failed")
                    request(0,body)
                    require(not send(channel,0,0,child,head_only=True),"stale preparation accepted")
                    require(send(channel,1,0,child),"preparation failed")
                    request(1,body[:start]+changed+body[start+width:],False)
                    request(2,body)
                    require(send(channel,3,0,child),"could not stage before restart")
                else:
                    request(0,body)
                proc.stdin.close()
                require(proc.wait(timeout=15)==0,"worker failed")
                log = proc.stderr.read().decode().splitlines()
                uses = [int(s.split("|")[2]) for s in log if s.startswith("early|")]
                require(uses==([1,0,0] if not attempt else [0]),"unexpected stale or mismatched reuse")
                require(log.count("prepared|16|16")==2-attempt,"wrong witness count")
    print("Stream recovery passed. Three matching CPU-verified roots and one invalid replacement rejected.")


if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("target",type=Path)
    p.add_argument("capture",type=Path)
    args=p.parse_args()
    run(args.target,args.capture)
