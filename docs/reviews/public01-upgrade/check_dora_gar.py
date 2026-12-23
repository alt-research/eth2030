"""Offline staging checks. Pass config/default.config.yml from the pinned Dora tree."""
import hashlib
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

import yaml

script = Path(__file__).resolve().parents[2] / "operations/run-public01-dora.sh"
source = script.read_text()
revision = re.search(r"readonly revision=([a-f0-9]{40})$", source, re.M)[1]
digest = re.search(r"readonly digest=(sha256:[a-f0-9]{64})$", source, re.M)[1]
defaults = Path(sys.argv[1]).resolve()
assert hashlib.sha256(defaults.read_bytes()).hexdigest() in source
registry = "us-central1-docker.pkg.dev/example/repo/dora"
image = f"{registry}@{digest}"
with tempfile.TemporaryDirectory() as tmp:
    home = Path(tmp)
    bindir = home / "bin"
    bindir.mkdir()
    launches = home / "launch"
    candidate = home / "dora-public01-3df9cf76"
    mocks = {
        "uname": "echo Linux x86_64",
        "id": "echo 1234",
        "ss": 'echo -n "${LISTENER:-}"',
        "curl": '''
case "$*" in
  *"/$REV/config/default.config.yml"*)
    if [[ -n "${WRONG_CONFIG:-}" ]]; then echo bad > "${!#}"
    else cp "$DEFAULTS" "${!#}"; fi ;;
  *beacon/genesis*) echo '{"data":{"genesis_time":"1797945763","genesis_validators_root":"0x333df897d846f16a4ea7862754dfb0b89934def29c41d607b99dfe8a799936f0"}}' ;;
  *config/spec*) echo '{"data":{"CONSENSUS_PROFILE":"eth2030-8288-p0-v6","GLOAS_FORK_VERSION":"0x82880006","GLOAS_FORK_EPOCH":"0","DEPOSIT_CHAIN_ID":"8288002","DEPOSIT_NETWORK_ID":"8288002"}}' ;;
  *node/syncing*) echo '{"data":{"is_syncing":false}}' ;;
  *finality_checkpoints*)
    epoch=104
    if [[ "$*" == *5053* && -n "${DIFFER:-}" ]]; then epoch=103; fi
    printf '{"data":{"finalized":{"epoch":"%s","root":"0x%064d"}}}' "$epoch" 1 ;;
  *eth_chainId*)
    if [[ "$*" == *8546* && -n "${WRONG_CHAIN:-}" ]]; then echo '{"result":"0x1"}'
    else echo '{"result":"0x7e7702"}'; fi ;;
  *eth_getBlockByNumber*) echo '{"result":{"hash":"0x877c98ab8270e784505e0b135bba22b1d0db6b12bdd31f3054c18a7e26fecffd"}}' ;;
  *) exit 1 ;;
esac
''',
        "docker": '''
case "$1" in
  pull) test "${!#}" = "$IMAGE" ;;
  image) echo "linux/amd64 $REV ${PROFILE:-eth2030-8288-p0-v6}" ;;
  ps) echo -n "${EXISTING:-}" ;;
  run)
    if [[ "$2" == --rm ]]; then
      [[ "$*" == *"--network none $IMAGE --help" ]]
    else
      echo "$*" >> "$HOME/launch"
    fi ;;
  *) exit 1 ;;
esac
''',
    }
    for name, commands in mocks.items():
        path = bindir / name
        path.write_text("#!/usr/bin/env bash\nset -eu\n" + commands + "\n")
        path.chmod(0o700)

    def run(mode, ok=False, **overrides):
        env = dict(HOME=tmp, PATH=f"{bindir}:{os.environ['PATH']}", GAR_IMAGE=registry,
                   DEFAULTS=str(defaults), REV=revision, IMAGE=image)
        env.update(overrides)
        result = subprocess.run(["bash", str(script), mode], env=env, text=True, capture_output=True)
        assert (result.returncode == 0) == ok, result.stderr

    run("verify", ok=True)
    run("stage", GAR_IMAGE=registry + ":latest")
    run("stage", PROFILE="old")
    run("stage", EXISTING=candidate.name)
    run("stage", LISTENER="occupied")
    run("stage", WRONG_CHAIN="1")
    run("stage", DIFFER="1")
    run("stage", WRONG_CONFIG="1")
    assert not launches.exists() and not candidate.exists()
    run("stage", ok=True)
    run("stage")
    cfg = yaml.safe_load((candidate / "public01.yaml").read_text())
    assert cfg["server"]["host"] == "127.0.0.1" and cfg["server"]["port"] == "18081"
    for key, port in (("beaconapi", 5052), ("executionapi", 8545)):
        assert [ep["url"] for ep in cfg[key]["endpoints"]] == [
            f"http://127.0.0.1:{port}", f"http://127.0.0.1:{port+1}"]
    assert cfg["executionIndexer"]["enabled"] and not cfg["rpcProxy"]["enabled"]
    assert cfg["database"]["sqlite"]["file"] == "/data/explorer.sqlite"
    assert cfg["blockDb"]["pebble"]["path"] == "/data/blocks.peb"
    line, = launches.read_text().splitlines()
    for expected in (image, "--network host", "--user 1234:1234", "--restart=no",
                     "/app/public01.yaml,readonly", "dst=/data", "--stop-signal SIGINT"):
        assert expected in line, expected
print("Dora image, configuration, isolation and repeat-start checks passed")
