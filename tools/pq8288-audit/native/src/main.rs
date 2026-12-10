//! Independent official SDK witness audit. No ETH2030 worker/prover code links.
use base64::{Engine, engine::general_purpose::STANDARD};
use lean_vm::{AggregateClaims, AggregateError, AggregateProof, OutputClaims};
use lean_vm::lean_sphincs::{LeanSphincsPublicKey, LeanSphincsSignature};
use serde::Deserialize;
use serde_json::json;
use std::{env, fs, path::Path};

#[derive(Clone, Deserialize)]
#[serde(rename_all = "PascalCase", deny_unknown_fields)]
struct Claim { key: [u8; 32], message: [u8; 32] }
#[derive(Deserialize)]
#[serde(rename_all = "PascalCase", deny_unknown_fields)]
struct Signature { claim: Claim, signature: String }
#[derive(Deserialize)]
#[serde(rename_all = "PascalCase")]
struct Request { signatures: Vec<Signature> }
#[derive(Deserialize)]
#[serde(rename_all = "PascalCase")]
struct Response { proof: String, claims: Vec<Claim> }
fn hex(bytes: &[u8]) -> String { bytes.iter().map(|b| format!("{b:02x}")).collect() }
fn sdk(claims: &[Claim]) -> AggregateClaims {
    AggregateClaims { lean_xmss: vec![], lean_sphincs: claims.iter().map(|c|
        (LeanSphincsPublicKey::from_bytes(&c.key), c.message)).collect(), da_commitment: None }
}
fn signature(raw: &[u8]) -> LeanSphincsSignature { LeanSphincsSignature::from_bytes(raw.try_into().unwrap()) }
fn main() {
    let args: Vec<_> = env::args().collect();
    assert!(args.len()==4, "usage: official-witness-audit RAW_REQUEST RESPONSE OUTPUT_DIR");
    let input: Request=serde_json::from_slice(&fs::read(&args[1]).unwrap()).unwrap();
    let response: Response=serde_json::from_slice(&fs::read(&args[2]).unwrap()).unwrap();
    assert!(!input.signatures.is_empty() && input.signatures.len()<=256);
    let out=Path::new(&args[3]);fs::create_dir(out).unwrap();
    lean_vm::setup(2);
    assert_eq!(lean_vm::PROTOCOL_VERSION,5);
    let vk=aggregation::unified_guest().bytecode().fiat_shamir_iv();
    assert_eq!(hex(&vk),"bc9850ae0acf80652a049b2ca3bad5ad3ffb7960e4c6756b9ad506f6b95cd246");
    let proof=STANDARD.decode(&response.proof).unwrap();
    let claims=sdk(&response.claims);
    assert!(AggregateProof::from_bytes(&proof).unwrap().verify(&claims),"actual GPU proof failed official SDK");
    let mut raw=Vec::new();
    for s in &input.signatures {
        let bytes=STANDARD.decode(&s.signature).unwrap();assert_eq!(bytes.len(),7740);
        let key=LeanSphincsPublicKey::from_bytes(&s.claim.key);
        assert!(lean_vm::lean_sphincs::verify(&key,&s.claim.message,&signature(&bytes)));
        raw.push((key,s.claim.message,bytes));
    }
    let mut order:Vec<_>=raw.iter().map(|(k,m,_)|(*k,*m)).collect();order.sort();order.dedup();
    assert_eq!(order.len(),raw.len(),"fault cases require unique claims");
    assert_eq!(order,claims.lean_sphincs,"raw witnesses must exactly cover the original proof");
    let valid=||raw.iter().map(|(k,m,s)|(*k,*m,signature(s))).collect::<Vec<_>>();
    let (positive_claims,positive)=lean_vm::aggregate(&[],vec![],valid(),None,OutputClaims::All,2).unwrap();
    assert!(positive.verify(&positive_claims));
    fs::write(out.join("official-stable-rebuilt.proof"),positive.to_bytes()).unwrap();
    let mut rows=Vec::new();
    for (index,(key,message,bytes)) in raw.iter().enumerate() {
        let mut bad=bytes.clone();*bad.last_mut().unwrap()^=1;
        assert!(!lean_vm::lean_sphincs::verify(key,message,&signature(&bad)));
        let mut witnesses=valid();witnesses[index].2=signature(&bad);
        // Intentionally invoke the official low-level aggregation API directly.
        // No host-side verify_direct precheck filters out this changed witness.
        let result=lean_vm::aggregate(&[],vec![],witnesses,None,OutputClaims::All,2);
        let error=match result {
            Err(error)=>error,
            Ok((c,p))=>{assert!(!p.verify(&c),"invalid witness produced an accepted proof");
                panic!("invalid witness unexpectedly completed proving");}
        };
        assert_eq!(error,AggregateError::ProvingFailed,"expected guest refusal, not a host shape check");
        rows.push(json!({"index":index,"changed_signature_offset":7739,
            "direct_signature_rejected":true,"official_low_level_error":"ProvingFailed",
            "host_signature_precheck_bypassed":true,"no_accepted_proof":true}));
        println!("{}",rows.last().unwrap());
    }
    // A healthy positive call after every failure distinguishes refusal from an
    // unavailable/poisoned prover. All cryptographic code is the official SDK's.
    let (post_claims,post)=lean_vm::aggregate(&[],vec![],valid(),None,OutputClaims::All,2).unwrap();
    assert!(post.verify(&post_claims));fs::write(out.join("official-stable-after-negatives.proof"),post.to_bytes()).unwrap();
    let mut preimage=Vec::new();for (key,message) in &claims.lean_sphincs {preimage.extend(key.to_bytes());preimage.extend(message);}
    let report=json!({"official_sdk_revision":"9d84a9bf3f07f812c6ad7b7126787defa8db61f4",
        "proof_protocol":5,"verifying_key":hex(&vk),"actual_gpu_proof_verified":true,"actual_proof_keccak256":hex(&keccak256::hash(&proof)),
        "private_profile_dependencies_hash":hex(&keccak256::hash(&preimage)),
        "original_raw_signatures":raw.len(),"official_stable_positive_before_and_after":true,
        "invalid_witness_cases":rows,"no_eth2030_or_gpu_verifier_linked":true});
    fs::write(out.join("report.json"),serde_json::to_vec_pretty(&report).unwrap()).unwrap();
}
