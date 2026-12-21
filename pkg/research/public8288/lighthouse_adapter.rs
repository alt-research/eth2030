// Compiled in a temporary crate alongside the pinned Lighthouse functions.
// Only the SSZ accessors and hash type are substituted. No node or Engine mock.
use serde_json::Value;
type Hash256 = [u8; 32];
trait EthSpec {}
impl EthSpec for () {}
struct ExecutionPayloadRef<'a, E>(&'a [Vec<u8>], &'a Option<Vec<u8>>, E);
impl<E> ExecutionPayloadRef<'_, E> {
    fn transactions(&self) -> &[Vec<u8>] {
        self.0
    }
    fn dependency_proof(&self) -> Result<&Option<Vec<u8>>, ()> {
        Ok(self.1)
    }
}
mod keccak {
    pub(super) fn keccak256(input: &[u8]) -> [u8; 32] {
        use tiny_keccak::{Hasher, Keccak};
        let mut out = [0; 32];
        let mut h = Keccak::v256();
        h.update(input);
        h.finalize(&mut out);
        out
    }
}
mod pq8288 {
    use alloy_rlp::{Encodable, Header};
    include!("rlp.inc");
}
include!("commitments.inc");

fn wire(v: &Value) -> Vec<u8> {
    hex::decode(v.as_str().unwrap()).unwrap()
}
#[test]
fn commitments_from_wires() {
    let v: Value = serde_json::from_str(include_str!("fixtures/vectors.json")).unwrap();
    let extra: Value = serde_json::from_str(include_str!("interop.json")).unwrap();
    let invalid: Value = serde_json::from_str(include_str!("fixtures/invalid.json")).unwrap();
    let mut txs = vec![];
    for row in v["cases"].as_array().unwrap() {
        let raw = wire(&row["wire"]);
        let mut rows = BTreeSet::new();
        let h = transaction(&raw, &mut rows).unwrap().unwrap();
        assert_eq!(hex::encode(h), &row["hash40"].as_str().unwrap()[..64]);
        assert_eq!(
            rows.iter().map(hex::encode).collect::<Vec<_>>(),
            *row["deps"].as_array().unwrap()
        );
        txs.push(raw);
    }
    for cases in [&invalid, &extra["reject"]] {
        for (name, raw) in cases.as_object().unwrap() {
            assert!(
                transaction(&wire(raw), &mut BTreeSet::new()).is_err(),
                "{name}"
            );
        }
    }
    for row in extra["engine"].as_array().unwrap() {
        let proof = match row["proof"].as_str().unwrap() {
            "absent" | "null" => None,
            "empty" => Some(vec![]),
            "v6" => Some(include_bytes!("fixtures/v6.proof").to_vec()),
            "v7" => Some(include_bytes!("fixtures/v7.proof").to_vec()),
            "limit" => Some(vec![0; 1 << 20]),
            "over" => Some(vec![0; (1 << 20) + 1]),
            _ => panic!(),
        };
        let inline = [wire(&extra["control"])];
        let group: &[Vec<u8>] = match row["transactions"].as_str().unwrap() {
            "empty" => &[],
            "inline" => &inline,
            "all" => &txs,
            _ => panic!(),
        };
        let result = commitments(ExecutionPayloadRef(group, &proof, ()));
        assert_eq!(result.is_ok(), row["commitments"], "{row}");
        if row["transactions"] == "all" && row["proof"] == "v6" {
            let (p, d) = result.unwrap().unwrap();
            assert_eq!(hex::encode(p), v["dependency_proof_hash"]);
            assert_eq!(hex::encode(d), v["block_deps_hash"]);
        }
    }
}
