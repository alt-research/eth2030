import copy
import importlib.util
from pathlib import Path
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location("history_control", Path(__file__).with_name("run-frame-history-control.py"))
history = importlib.util.module_from_spec(spec)
spec.loader.exec_module(history)


class FrameHistoryTests(unittest.TestCase):
    def test_history_rejects_pre_checkpoint_fix_or_foreign_source_images(self):
        evidence = {"source": "tested-merge", "execution_source": "tested-merge",
                    "consensus_source": history.HISTORY_CL_REVISION}
        history.require_sources(evidence)
        for field, wrong in (("consensus_source", "bc56927fdb0c31f908286ec39013e4452864dc18"),
                             ("consensus_source", ""), ("execution_source", "other-merge"),
                             ("source", "")):
            with self.subTest(field=field, wrong=wrong), self.assertRaises(ValueError):
                history.require_sources(dict(evidence, **{field: wrong}))

    def test_history_profile_explicitly_selects_private_rpc_and_only_local_paymaster(self):
        text = history.private_history_profile()
        self.assertEqual(text.count('"--rpc.allow-insecure"'), 2)
        self.assertEqual(text.count('"--experimental-frame-paymaster-v1"'), 2)
        self.assertNotIn("--experimental-frame-paymaster-12041", text)
        self.assertEqual(text.count("eth2030:feature-local-v1"), 2)

    def fixture(self):
        return {"version": "heze", "execution_optimistic": False, "finalized": True,
                "data": {"message": {"beacon_block_root": "beacon", "payload": {"block_hash": "execution", "transactions": ["0x06"]}}, "signature": "signature"}}

    def test_historical_read_requires_original_transaction_and_both_roots(self):
        with patch.object(history.verifier, "command", return_value="tx"):
            result = history.check_historical_envelope(self.fixture(), "execution", "tx", ["commitment"], "beacon")
        self.assertEqual(result["raw_transaction"], "0x06")
        for path, value in ((["execution_optimistic"], True), (["finalized"], False),
                            (["data", "message", "beacon_block_root"], "other"),
                            (["data", "message", "payload", "block_hash"], "other")):
            fixture = copy.deepcopy(self.fixture())
            cursor = fixture
            for key in path[:-1]:
                cursor = cursor[key]
            cursor[path[-1]] = value
            with patch.object(history.verifier, "command", return_value="tx"):
                with self.assertRaises(ValueError):
                    history.check_historical_envelope(fixture, "execution", "tx", [], "beacon")

    def test_trusted_checkpoint_alone_does_not_prove_frame_history(self):
        with patch.object(history.verifier, "command", return_value="different-tx"):
            with self.assertRaisesRegex(ValueError, "original Frame"):
                history.check_historical_envelope(self.fixture(), "execution", "tx", [], "beacon")

    def test_blob_restart_requires_original_receipt_storage_and_balances(self):
        original = {"transaction": "tx", "receipt": {"blockNumber": "0x2"}, "balances": [10, 5]}
        def rpc(_url, method, *args):
            if method == "eth_getTransactionReceipt":
                return original["receipt"]
            if method == "eth_getStorageAt":
                return "0x0" if args[-1] == "0x1" else "0x1"
            return "0xa" if args[-1] == "0x1" else "0x5"
        with patch.object(history.control, "rpc", side_effect=rpc):
            self.assertEqual(history.blob_readback("rpc", original)["storage"], [0, 1])
        for changed_method in ("eth_getTransactionReceipt", "eth_getStorageAt", "eth_getBalance"):
            def wrong(url, method, *args):
                if method == changed_method:
                    return {"blockNumber": "0x3"} if method == "eth_getTransactionReceipt" else "0xff"
                return rpc(url, method, *args)
            with patch.object(history.control, "rpc", side_effect=wrong):
                with self.assertRaises(RuntimeError):
                    history.blob_readback("rpc", original)

    def complete(self):
        evidence = {"schema_version": 2, "source": "native", "execution_source": "native", "consensus_source": history.HISTORY_CL_REVISION,
                    "package": history.control.PACKAGE_REV, "result": "pass", "enclave_removed": True, "remaining_containers": [], "remaining_volumes": []}
        items, envelopes = [], []
        for index in range(2):
            receipt = {"type": "0x6", "status": "0x1", "payer": history.PAYMASTER, "transactionHash": "tx", "blockHash": "execution",
                       "blockNumber": "0x2", "gasUsed": "0x100", "frameResults": [{"status": "0x1", "stateGasUsed": "0x0"}] * 2 + [{"status": "0x1", "stateGasUsed": hex(97920)}]}
            block = {"hash": "execution", "number": "0x2", "transactions": ["tx"], "stateRoot": "state", "baseFeePerGas": "0x1"}
            charge = 256 * 1000000001
            commitments = []
            if index:
                receipt.update(blobGasUsed=hex(131072), blobGasPrice="0x2")
                charge += 131072 * 2
                commitments = ["0x" + "00" * 48]
            bid = {"block_hash": "execution", "blob_kzg_commitments": commitments}
            proposal = {"finalized": True, "execution_optimistic": False, "data": {"message": {"slot": "10", "body": {"signed_execution_payload_bid": {"message": bid}}}}}
            header = {"data": {"root": "beacon"}}
            proof = {"beacon_blocks": [copy.deepcopy(proposal), copy.deepcopy(proposal)], "execution_heads": [{"number": "0x20"}] * 2,
                     "execution_blocks": [copy.deepcopy(block), copy.deepcopy(block)]}
            item = {"transaction": "tx", "block_hash": "execution", "raw_transaction": "0x06", "execution_block": block, "finality": proof}
            if index:
                word = bytearray(history.hashlib.sha256(bytes(48)).digest()); word[0] = 1
                item.update(slot=10, receipt=receipt, commitments=commitments, balances=[charge, 0], charge=str(charge),
                            transaction_readback={"blobVersionedHashes": ["0x" + word.hex()]})
            else:
                frame = {"receipt": receipt, "balances": {"payer": [charge, 0], "sender": [1, 1]}, "storage": ["0x0", "0x1"],
                         "state_root": "state", "payer_charge": str(charge)}
                item.update(proposal_slot=10, frame=frame, peer_readbacks=[copy.deepcopy(frame), copy.deepcopy(frame)],
                            signed_inclusion_list={"message": {"slot": "9", "transactions": ["0x06"]}}, committee_el=1, proposer_el=2)
            items.append(item)
            envelopes.append({"envelope": self.fixture(), "raw_transaction": "0x06", "commitments": commitments,
                              "original_headers": [copy.deepcopy(header), copy.deepcopy(header)], "observer_header": header,
                              "original_blocks": [copy.deepcopy(proposal), copy.deepcopy(proposal)], "observer_block": proposal})
        evidence.update(sponsored=items[0], blob=items[1], after_restart=copy.deepcopy(items[0]["frame"]),
                        blob_after_restart={"receipt": copy.deepcopy(items[1]["receipt"]), "storage": [0, 1], "balances": items[1]["balances"]},
                        observer={"source_revision": history.HISTORY_CL_REVISION, "image_id": "image", "memory": 1024,
                                  "join_slot": "20", "historical_envelopes": envelopes})
        return evidence

    def test_complete_history_and_adversarial_raw_admission(self):
        with patch.object(history.verifier, "command", return_value="tx"):
            self.assertEqual(history.admit_history(self.complete(), "native")["result"], "pass")
        for mutation in ("schema", "source", "cleanup", "observer-source", "early-observer", "envelopes", "raw", "root", "unrelated-bid", "optimistic", "finality", "execution-finality", "charge", "blob-charge", "commitment", "storage", "peer", "restart", "inclusion"):
            evidence = self.complete()
            historical = evidence["observer"]["historical_envelopes"][1]
            if mutation == "schema": evidence["schema_version"] = 1
            if mutation == "source": evidence["source"] = "other"
            if mutation == "cleanup": evidence["remaining_volumes"] = ["leak"]
            if mutation == "observer-source": evidence["observer"]["source_revision"] = "other"
            if mutation == "early-observer": evidence["observer"]["join_slot"] = "10"
            if mutation == "envelopes": evidence["observer"]["historical_envelopes"].pop()
            if mutation == "raw": historical["envelope"]["data"]["message"]["payload"]["transactions"] = ["0x07"]
            if mutation == "root": historical["original_headers"][1]["data"]["root"] = "other"
            if mutation == "unrelated-bid": historical["observer_block"]["data"]["message"]["body"]["signed_execution_payload_bid"]["message"]["block_hash"] = "other"
            if mutation == "optimistic": historical["original_blocks"][1]["execution_optimistic"] = True
            if mutation == "finality": evidence["blob"]["finality"]["beacon_blocks"][1]["finalized"] = False
            if mutation == "execution-finality": evidence["blob"]["finality"]["execution_heads"] = [{"number": "0x0"}] * 2
            if mutation == "charge": evidence["sponsored"]["frame"]["payer_charge"] = "0"
            if mutation == "blob-charge": evidence["blob"]["charge"] = "0"
            if mutation == "commitment": evidence["blob"]["transaction_readback"]["blobVersionedHashes"] = []
            if mutation == "storage": evidence["sponsored"]["frame"]["storage"] = ["0x0", "0x0"]
            if mutation == "peer": evidence["sponsored"]["peer_readbacks"].pop()
            if mutation == "restart": evidence["blob_after_restart"]["storage"] = [0, 0]
            if mutation == "inclusion": evidence["sponsored"]["signed_inclusion_list"]["message"]["transactions"] = []
            with self.subTest(mutation=mutation), patch.object(history.verifier, "command", return_value="tx"), self.assertRaises(ValueError):
                history.admit_history(evidence, "native")


if __name__ == "__main__":
    unittest.main()
