//! Experimental EIP-8288 statement binding. The SDK and guest are unmodified.
//! This profile is separate from the historical protocol-1 private aggregator.
use aggregation::{AggregateClaims, AggregateProof, unified_guest};
use lean_vm::lean_sphincs::{LeanSphincsPublicKey, LeanSphincsSignature};
use serde::{Deserialize, Serialize};
use verifier::E;

pub const REVISION: &str = "9d84a9bf3f07f812c6ad7b7126787defa8db61f4";
pub const PROFILE: &str = "eip8288-7188434f-leanvm022-v1";
pub const IPC_VERSION: u32 = 3;
pub const MAX_PROOF: usize = 1 << 20;
pub const MAX_CLAIMS: usize = 87381;
pub const XMSS_SIGNATURE_BYTES: usize = 1556;

/// Public verification input only: signing keys/counters never cross worker IPC.
#[derive(Clone, Debug, Serialize, Deserialize)]
#[serde(deny_unknown_fields, rename_all = "PascalCase")]
pub struct XmssInput {
    pub key: [u8; 32],
    pub message: [u8; 32],
    #[serde(with = "wire_bytes")]
    pub signature: Vec<u8>,
    // Signer/request qualification may bind a chosen leaf; consensus accepts
    // the actual carried leaf and does not derive it from a slot or purpose.
    pub expected_leaf: Option<u32>,
}

pub fn verify_xmss(input: &XmssInput) -> bool {
    use lean_vm::lean_xmss::{LeanXmssPublicKey, LeanXmssSignature};
    const _: () = assert!(lean_vm::lean_xmss::SIG_SIZE == XMSS_SIGNATURE_BYTES);
    let Ok(bytes) = input.signature.as_slice().try_into() else {
        return false;
    };
    let signature = LeanXmssSignature::from_bytes(bytes);
    if input
        .expected_leaf
        .is_some_and(|leaf| leaf != signature.leaf_index())
    {
        return false;
    }
    lean_vm::lean_xmss::verify(
        &LeanXmssPublicKey::from_bytes(&input.key),
        &input.message,
        &signature,
    )
}

/// Published consensus-specs97ce1a2d known-answer input, not a local signer.
/// The published seed is deliberately not used to generate another signature.
pub fn qualification_xmss() -> Result<XmssInput, &'static str> {
    #[derive(Deserialize)]
    struct Kat {
        leaf_index: u32,
        message: String,
        pubkey: String,
        signature: String,
    }
    let kat: Kat = serde_json::from_str(include_str!("../testdata/xmss-kat-97ce1a2d.json"))
        .map_err(|_| "KAT JSON")?;
    fn hex(raw: &str) -> Result<Vec<u8>, &'static str> {
        if !raw.is_ascii() || !raw.len().is_multiple_of(2) {
            return Err("KAT hex");
        }
        raw.as_bytes()
            .as_chunks::<2>()
            .0
            .iter()
            .map(|x| {
                let s = std::str::from_utf8(x).map_err(|_| "KAT hex")?;
                u8::from_str_radix(s, 16).map_err(|_| "KAT hex")
            })
            .collect()
    }
    Ok(XmssInput {
        key: hex(&kat.pubkey)?.try_into().map_err(|_| "KAT key")?,
        message: hex(&kat.message)?.try_into().map_err(|_| "KAT message")?,
        signature: hex(&kat.signature)?,
        expected_leaf: Some(kat.leaf_index),
    })
}

#[derive(Clone, Debug, PartialEq, Eq, PartialOrd, Ord, Serialize, Deserialize)]
#[serde(deny_unknown_fields, rename_all = "PascalCase")]
pub struct Claim {
    pub key: [u8; 32],
    pub message: [u8; 32],
}

pub fn canonical(claims: &[Claim]) -> Result<Vec<Claim>, &'static str> {
    if claims.len() > MAX_CLAIMS {
        return Err("claim budget");
    }
    let mut claims = claims.to_vec();
    claims.sort_unstable();
    claims.dedup();
    Ok(claims)
}

pub fn claims_digest(claims: &[Claim]) -> Result<[u8; 32], &'static str> {
    let claims = canonical(claims)?;
    let mut bytes = Vec::with_capacity(claims.len() * 64);
    for c in claims {
        bytes.extend(c.key);
        bytes.extend(c.message);
    }
    Ok(keccak256::hash(&bytes))
}

pub fn verifying_key() -> [u8; 32] {
    unified_guest().bytecode().fiat_shamir_iv()
}

fn sdk_claims(claims: &[Claim]) -> Result<AggregateClaims, &'static str> {
    Ok(AggregateClaims {
        lean_xmss: vec![],
        lean_sphincs: canonical(claims)?
            .into_iter()
            .map(|c| (LeanSphincsPublicKey::from_bytes(&c.key), c.message))
            .collect(),
        da_commitment: None,
    })
}

/// Header-only verification, without receiving or trusting the full claim list.
/// The statement includes both empty XMSS and absent DA; neither may be smuggled
/// into an EL proof. Check the deferred bytecode claim AFTER the VM proof, as
/// AggregateProof::verify does. Omitting that check would be unsound.
pub fn verify_header(proof: &[u8], deps_hash: [u8; 32], vk: [u8; 32]) -> bool {
    if proof.is_empty() || proof.len() > MAX_PROOF || vk != verifying_key() {
        return false;
    }
    let program = unified_guest();
    let vars = program.stacked_bytecode().len().trailing_zeros() as usize;
    let Some((deferred, execution)) = proof.split_at_checked((vars + 1) * 16) else {
        return false;
    };
    let mut preimage = Vec::with_capacity(128 + deferred.len());
    preimage.extend(vk);
    preimage.extend(keccak256::hash(&[])); // empty XMSS claims
    preimage.extend(deps_hash);
    preimage.extend(verifier::da::digest(None));
    preimage.extend(deferred);
    let input = keccak256::hash(&preimage);
    if verifier::verify_execution(program.bytecode(), &input, execution).is_err() {
        return false;
    }
    let scalar = |b: &[u8]| {
        E::new(
            u64::from_le_bytes(b[..8].try_into().unwrap()),
            u64::from_le_bytes(b[8..16].try_into().unwrap()),
        )
    };
    let point: Vec<_> = deferred[..vars * 16]
        .as_chunks::<16>()
        .0
        .iter()
        .map(|bytes| scalar(bytes))
        .collect();
    let value = scalar(&deferred[vars * 16..]);
    let expected = if point.iter().all(|x| *x == E::ZERO) {
        E::new(program.stacked_bytecode()[0], 0)
    } else {
        let Ok(value) = program.bytecode().evaluate(&point) else {
            return false;
        };
        value
    };
    value == expected
}

pub fn verify_exact(proof: &[u8], claims: &[Claim]) -> bool {
    if proof.is_empty() || proof.len() > MAX_PROOF {
        return false;
    }
    let (Ok(claims), Ok(digest)) = (sdk_claims(claims), claims_digest(claims)) else {
        return false;
    };
    // Cross-check the independently constructed header statement against the
    // SDK's complete-claim verifier. Both are mandatory for admitted artifacts.
    let Some(parsed) = AggregateProof::from_bytes(proof) else {
        return false;
    };
    parsed.verify(&claims) && verify_header(proof, digest, verifying_key())
}

pub fn verify_direct(claim: &Claim, signature: &[u8]) -> bool {
    let Ok(bytes) = signature.try_into() else {
        return false;
    };
    lean_vm::lean_sphincs::verify(
        &LeanSphincsPublicKey::from_bytes(&claim.key),
        &claim.message,
        &LeanSphincsSignature::from_bytes(bytes),
    )
}

#[derive(Clone, Debug, Serialize, Deserialize)]
#[serde(deny_unknown_fields, rename_all = "PascalCase")]
pub struct Artifact {
    #[serde(with = "wire_bytes")]
    pub proof: Vec<u8>,
    pub claims: Vec<Claim>,
}

#[derive(Clone, Debug, Serialize, Deserialize)]
#[serde(deny_unknown_fields, rename_all = "PascalCase")]
pub struct Signature {
    pub claim: Claim,
    #[serde(with = "wire_bytes")]
    pub signature: Vec<u8>,
}

pub fn prove(
    children: &[Artifact],
    signatures: &[Signature],
    keep: Option<&[Claim]>,
) -> Result<Artifact, &'static str> {
    if children.len() > 16 || signatures.len() > 256 || children.is_empty() && signatures.is_empty()
    {
        return Err("proving budget");
    }
    // Native aggregation assumes child validity. Never use a decoded but
    // unverified child, even if the circuit would eventually fail proving it.
    let mut verified = vec![];
    for child in children {
        if !verify_exact(&child.proof, &child.claims) {
            return Err("invalid child");
        }
        verified.push((
            sdk_claims(&child.claims)?,
            AggregateProof::from_bytes(&child.proof).ok_or("invalid child")?,
        ));
    }
    let mut raw = vec![];
    for s in signatures {
        if !verify_direct(&s.claim, &s.signature) {
            return Err("invalid signature");
        }
        raw.push((
            LeanSphincsPublicKey::from_bytes(&s.claim.key),
            s.claim.message,
            LeanSphincsSignature::from_bytes(
                s.signature
                    .as_slice()
                    .try_into()
                    .map_err(|_| "signature length")?,
            ),
        ));
    }
    let only = keep.map(sdk_claims).transpose()?;
    if only.as_ref().is_some_and(|x| x.lean_sphincs.is_empty()) {
        return Err("empty keep");
    }
    let output = only
        .as_ref()
        .map_or(lean_vm::OutputClaims::All, lean_vm::OutputClaims::Only);
    lean_vm::setup(2);
    let (claims, proof) = lean_vm::aggregate(&verified, vec![], raw, None, output, 2)
        .map_err(|_| "prover unavailable")?;
    let artifact = Artifact {
        proof: proof.to_bytes(),
        claims: claims
            .lean_sphincs
            .into_iter()
            .map(|(k, message)| Claim {
                key: k.to_bytes(),
                message,
            })
            .collect(),
    };
    if !verify_exact(&artifact.proof, &artifact.claims) {
        return Err("prover output failed verification");
    }
    Ok(artifact)
}

pub mod wire_bytes {
    use base64::{Engine, engine::general_purpose::STANDARD};
    use serde::{Deserialize, Deserializer, Serializer};
    pub fn serialize<S: Serializer>(value: &[u8], serializer: S) -> Result<S::Ok, S::Error> {
        serializer.serialize_str(&STANDARD.encode(value))
    }
    pub fn deserialize<'de, D: Deserializer<'de>>(deserializer: D) -> Result<Vec<u8>, D::Error> {
        let raw = String::deserialize(deserializer)?;
        STANDARD.decode(raw).map_err(serde::de::Error::custom)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn official_xmss_022_known_answer_and_actual_leaf_binding() {
        let original = qualification_xmss().unwrap();
        assert_eq!(original.signature.len(), XMSS_SIGNATURE_BYTES);
        assert!(verify_xmss(&original));
        let mut wrong = original.clone();
        wrong.expected_leaf = None;
        assert!(verify_xmss(&wrong));
        wrong.expected_leaf = Some(0);
        assert!(!verify_xmss(&wrong));
        wrong = original.clone();
        wrong.message[0] ^= 1;
        assert!(!verify_xmss(&wrong));
        wrong = original.clone();
        wrong.key[0] ^= 1;
        assert!(!verify_xmss(&wrong));
        wrong = original.clone();
        wrong.signature[0] ^= 1;
        assert!(!verify_xmss(&wrong));
        wrong = original.clone();
        wrong.signature[1555] ^= 1;
        assert!(!verify_xmss(&wrong));
        wrong = original.clone();
        wrong.signature.resize(2404, 0);
        assert!(!verify_xmss(&wrong));
        wrong = original;
        wrong.signature.pop();
        assert!(!verify_xmss(&wrong));
    }
    #[test]
    fn digest_order_and_boundaries() {
        let a = Claim {
            key: [2; 32],
            message: [1; 32],
        };
        let b = Claim {
            key: [1; 32],
            message: [2; 32],
        };
        assert_eq!(
            claims_digest(&[a.clone(), b.clone(), a.clone()]).unwrap(),
            keccak256::hash(
                &[
                    b.key.as_slice(),
                    b.message.as_slice(),
                    a.key.as_slice(),
                    a.message.as_slice()
                ]
                .concat()
            )
        );
        assert!(!verify_direct(&a, &[0; 7740]));
        assert!(!verify_header(&[0; 32], [0; 32], [0; 32]));
        assert!(canonical(&vec![a; MAX_CLAIMS + 1]).is_err());
    }
}
