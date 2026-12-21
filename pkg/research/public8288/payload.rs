// Independent offline payload reader. Never takes dependencies from the prover.
use rlp::{Rlp, RlpStream};
use serde_json::Value;
use sha2::{Digest, Sha256};
use std::collections::BTreeSet;
use tiny_keccak::{Hasher, Keccak};

fn hash<const N: usize>(bytes: &[u8]) -> [u8; N] {
    let mut h = Keccak::v256();
    h.update(bytes);
    let mut out = [0; N];
    h.finalize(&mut out);
    out
}
fn bytes(x: &Value) -> Vec<u8> {
    hex::decode(x.as_str().unwrap()).unwrap()
}
fn valid_claim(b: &[u8]) -> bool {
    b.len() == 70 && b[..2] == [36, 32] && b[2..38].iter().any(|&v| v != 0)
}
struct Facts {
    hash40: [u8; 40],
    id: [u8; 32],
    witness: [u8; 32],
    deps: BTreeSet<Vec<u8>>,
    gas: u64,
}
fn field<'a>(v: Rlp<'a>) -> Option<&'a [u8]> {
    v.is_data().then_some(())?;
    let data = v.data().ok()?;
    // rlp::Rlp::data returns the payload even for a needless short-string prefix.
    if data.len() == 1 && data[0] < 0x80 && v.as_raw().len() != 1 {
        return None;
    }
    Some(data)
}
fn integer(v: Rlp<'_>) -> Option<()> {
    let b = field(v)?;
    (b.len() <= 32 && b.first() != Some(&0)).then_some(())
}
fn count(v: &Rlp<'_>, max: usize) -> Option<usize> {
    let mut left = v.data().ok()?;
    v.is_list().then_some(())?;
    let mut n = 0;
    while !left.is_empty() {
        if n >= max {
            return None;
        }
        left = left.get(Rlp::new(left).payload_info().ok()?.total()..)?;
        n += 1;
    }
    Some(n)
}
// Decode just the transaction shapes exercised by the profile fixtures.
fn inspect(wire: &[u8]) -> Option<Facts> {
    let (6, body) = wire.split_first()? else {
        return None;
    };
    let tx = Rlp::new(body);
    if tx.payload_info().ok()?.total() != body.len()
        || count(&tx, 7)? != 7
        || count(&tx.at(1).ok()?, 0)? != 0
        || tx.val_at::<u64>(2).ok()? == u64::MAX
        || field(tx.at(3).ok()?)?.len() != 20
    {
        return None;
    }
    integer(tx.at(0).ok()?)?;
    let fees = tx.at(5).ok()?;
    if count(&fees, 2)? != 2 {
        return None;
    }
    for i in 0..2 {
        integer(fees.at(i).ok()?)?;
    }
    let blobs = tx.at(6).ok()?;
    for i in 0..count(&blobs, 6)? {
        if field(blobs.at(i).ok()?)?.len() != 32 {
            return None;
        }
    }
    let frames = tx.at(4).ok()?;
    let n = count(&frames, 64)?;
    if n == 0 {
        return None;
    }

    let mut elided = RlpStream::new_list(7);
    for i in 0..4 {
        elided.append_raw(tx.at(i).ok()?.as_raw(), 1);
    }
    elided.begin_list(n);
    let mut phase = 0;
    let mut digests = Vec::new();
    let mut raw = Vec::new();
    let mut verifier = [0; 20];
    verifier[18..].copy_from_slice(&[0x81, 0xa3]);
    for i in 0..n {
        let f = frames.at(i).ok()?;
        if count(&f, 6)? != 6 {
            return None;
        }
        let mode: u8 = f.val_at(0).ok()?;
        let data = field(f.at(5).ok()?)?;
        let limits = f.at(3).ok()?;
        integer(f.at(4).ok()?)?;
        if count(&limits, 2)? != 2
            || f.val_at::<u8>(1).ok()? > 7
            || (mode != 2 && !field(f.at(4).ok()?)?.is_empty())
        {
            return None;
        }
        limits.val_at::<u64>(1).ok()?;
        let gas = limits.val_at::<u64>(0).ok()?;
        if matches!(mode, 3 | 5)
            && (f.val_at::<u8>(1).ok()? != 0
                || f.val_at::<u64>(4).ok()? != 0
                || limits.val_at::<u64>(1).ok()? != 0)
        {
            return None;
        }
        let target = field(f.at(2).ok()?)?;
        if !matches!(target.len(), 0 | 20) {
            return None;
        }
        match mode {
            3 => {
                if phase != 0
                    || target != verifier
                    || gas < 21300
                    || data.len() != 5716
                    || !valid_claim(&data[..70])
                {
                    return None;
                }
                digests.extend(hash::<32>(&data[70..]));
                elided.begin_list(6);
                for j in 0..5 {
                    elided.append_raw(f.at(j).ok()?.as_raw(), 1);
                }
                elided.begin_list(2).append(&&data[..70]).append(&5646u64);
                continue;
            }
            5 => {
                if phase > 1
                    || !target.is_empty()
                    || data.is_empty()
                    || data.len() > 90 * 256
                    || data.len() % 90 != 0
                    || gas != 3000 * (data.len() / 90) as u64
                {
                    return None;
                }
                phase = 1;
                for d in data.as_chunks::<90>().0 {
                    if d[..20] != verifier || !valid_claim(&d[20..]) {
                        return None;
                    }
                    raw.push(d.to_vec());
                }
            }
            0..=2 => phase = 2,
            _ => return None,
        }
        elided.append_raw(f.as_raw(), 1);
    }
    for i in 5..7 {
        elided.append_raw(tx.at(i).ok()?.as_raw(), 1);
    }
    let hash40 = hash::<40>(&[&[6][..], &elided.out()].concat());
    let witness = hash::<32>(&digests);
    let mut pair = RlpStream::new_list(2);
    pair.append(&&hash40[..32]).append(&witness.as_slice());
    let id = hash::<32>(&[&[6][..], &pair.out()].concat());
    let gas = raw.len() as u64 * 30000;
    for dep in &mut raw {
        if dep[58..] == [0; 32] {
            dep[58..].copy_from_slice(&hash40[..32]);
        }
    }
    Some(Facts {
        hash40,
        id,
        witness,
        deps: raw.into_iter().collect(),
        gas,
    })
}

fn root(data: &[u8]) -> Option<[u8; 32]> {
    if data.len() > 1 << 20 {
        return None;
    }
    let mut tree = data.to_vec();
    tree.resize(1 << 20, 0);
    for _ in 0..15 {
        tree = tree
            .as_chunks::<64>()
            .0
            .iter()
            .flat_map(Sha256::digest)
            .collect();
    }
    let mut length = [0; 32];
    length[..8].copy_from_slice(&(data.len() as u64).to_le_bytes());
    Some(
        Sha256::new()
            .chain_update(tree)
            .chain_update(length)
            .finalize()
            .into(),
    )
}

#[test]
fn payload() {
    let v: Value = serde_json::from_str(include_str!("fixtures/vectors.json")).unwrap();
    let mut union = BTreeSet::new();
    let cases = v["cases"].as_array().unwrap();
    assert_eq!(cases.len(), 7);
    for row in cases {
        let x = inspect(&bytes(&row["wire"])).unwrap();
        assert_eq!(hex::encode(x.hash40), row["hash40"]);
        assert_eq!(hex::encode(x.id), row["tx_hash"]);
        assert_eq!(hex::encode(x.witness), row["witness_hash"]);
        assert_eq!(x.gas, row["proof_gas"]);
        assert_eq!(
            x.deps.iter().map(hex::encode).collect::<Vec<_>>(),
            *row["deps"].as_array().unwrap()
        );
        union.extend(x.deps);
    }
    assert_eq!(union.len(), 16);
    let deps = union.into_iter().flatten().collect::<Vec<_>>();
    let claims = deps
        .as_chunks::<90>()
        .0
        .iter()
        .flat_map(|d| d[22..].iter().copied().chain([0; 4]))
        .collect::<Vec<_>>();
    assert_eq!(hex::encode(claims), v["claims"]);
    assert_eq!(hex::encode(hash::<32>(&deps)), v["block_deps_hash"]);
    let proof = include_bytes!("fixtures/v6.proof");
    assert_eq!(hex::encode(hash::<32>(proof)), v["dependency_proof_hash"]);
    assert_ne!(
        hex::encode(hash::<32>(include_bytes!("fixtures/v7.proof"))),
        v["dependency_proof_hash"]
    );
    assert_eq!(hex::encode(root(proof).unwrap()), v["ssz_proof_root"]);
    assert_eq!(hex::encode(root(&[]).unwrap()), v["empty_ssz_proof_root"]);
    assert!(root(&vec![0; 1 << 20]).is_some());
    assert!(root(&vec![0; (1 << 20) + 1]).is_none());
}
#[test]
fn negative() {
    let v: Value = serde_json::from_str(include_str!("fixtures/invalid.json")).unwrap();
    assert_eq!(v.as_object().unwrap().len(), 19);
    for (name, wire) in v.as_object().unwrap() {
        assert!(inspect(&bytes(wire)).is_none(), "{name}");
    }
}

#[test]
fn interop() {
    let v: Value = serde_json::from_str(include_str!("interop.json")).unwrap();
    assert!(inspect(&bytes(&v["control"])).unwrap().deps.is_empty());
    for (name, wire) in v["reject"].as_object().unwrap() {
        assert!(inspect(&bytes(wire)).is_none(), "{name}");
    }
}

#[test]
fn reject_noncanonical_byte_fields() {
    assert_eq!(field(Rlp::new(&[1])), Some(&[1][..]));
    assert_eq!(field(Rlp::new(&[0x81, 128])), Some(&[128][..]));
    assert_eq!(field(Rlp::new(&[0x81, 1])), None);
}
