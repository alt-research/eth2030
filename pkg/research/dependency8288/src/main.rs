use eth2030_dependency8288_worker::*;
use serde::{Deserialize, Serialize};
use std::io::{Read, Write};

#[derive(Deserialize)]
#[serde(deny_unknown_fields, rename_all = "PascalCase")]
struct Request {
    version: u32,
    action: String,
    #[serde(default, with = "wire_bytes")]
    proof: Vec<u8>,
    #[serde(default)]
    claims: Vec<Claim>,
    #[serde(default)]
    children: Vec<Artifact>,
    #[serde(default)]
    signatures: Vec<Signature>,
    keep: Option<Vec<Claim>>,
    deps_hash: Option<[u8; 32]>,
    verifying_key: Option<[u8; 32]>,
    xmss: Option<XmssInput>,
}

#[derive(Serialize)]
#[serde(rename_all = "PascalCase")]
struct Response {
    version: u32,
    lean_vm_revision: &'static str,
    proof_protocol: u32,
    profile: &'static str,
    verifying_key: [u8; 32],
    status: &'static str,
    #[serde(with = "wire_bytes")]
    proof: Vec<u8>,
    claims: Vec<Claim>,
}

fn execute(r: Request) -> Result<Response, &'static str> {
    if r.version != IPC_VERSION
        || r.proof.len() > MAX_PROOF
        || r.claims.len() > MAX_CLAIMS
        || r.children.len() > 16
        || r.signatures.len() > 256
        || r.keep.as_ref().is_some_and(|x| x.len() > MAX_CLAIMS)
    {
        return Err("worker version/budget");
    }
    for c in &r.children {
        if c.proof.is_empty() || c.proof.len() > MAX_PROOF || c.claims.len() > MAX_CLAIMS {
            return Err("child budget");
        }
    }
    if r.signatures.iter().any(|s| s.signature.len() != 7740) {
        return Err("signature budget");
    }
    let mut out = Response {
        version: IPC_VERSION,
        lean_vm_revision: REVISION,
        proof_protocol: lean_vm::PROTOCOL_VERSION,
        profile: PROFILE,
        verifying_key: verifying_key(),
        status: "unavailable",
        proof: vec![],
        claims: vec![],
    };
    let no_prove_inputs = r.children.is_empty() && r.signatures.is_empty() && r.keep.is_none();
    let no_header = r.deps_hash.is_none() && r.verifying_key.is_none();
    if r.xmss.is_some() && r.action != "verify_xmss" {
        return Err("unexpected XMSS input");
    }
    let valid = match r.action.as_str() {
        "verify_xmss"
            if r.proof.is_empty()
                && r.claims.is_empty()
                && no_prove_inputs
                && no_header
                && r.xmss.is_some() =>
        {
            verify_xmss(r.xmss.as_ref().unwrap())
        }
        "ready" if r.proof.is_empty() && r.claims.is_empty() && no_prove_inputs && no_header => {
            out.status = "ready";
            return Ok(out);
        }
        "verify_header"
            if !r.proof.is_empty()
                && r.claims.is_empty()
                && no_prove_inputs
                && r.deps_hash.is_some()
                && r.verifying_key.is_some() =>
        {
            verify_header(&r.proof, r.deps_hash.unwrap(), r.verifying_key.unwrap())
        }
        "verify" if !r.proof.is_empty() && !r.claims.is_empty() && no_prove_inputs && no_header => {
            verify_exact(&r.proof, &r.claims)
        }
        "verify_direct"
            if r.proof.is_empty()
                && r.claims.is_empty()
                && r.children.is_empty()
                && r.keep.is_none()
                && r.signatures.len() == 1
                && no_header =>
        {
            verify_direct(&r.signatures[0].claim, &r.signatures[0].signature)
        }
        "prove" if r.proof.is_empty() && r.claims.is_empty() && no_header => {
            if let Ok(a) = prove(&r.children, &r.signatures, r.keep.as_deref()) {
                out.proof = a.proof;
                out.claims = a.claims;
                out.status = "proved";
            }
            return Ok(out);
        }
        _ => return Err("worker action/shape"),
    };
    out.status = if valid { "valid" } else { "invalid" };
    Ok(out)
}

fn serve() -> Result<(), Box<dyn std::error::Error>> {
    // Bound the JSON before deserializing attacker-influenced public material.
    let mut raw = vec![];
    std::io::stdin()
        .take((64 << 20) + 1)
        .read_to_end(&mut raw)?;
    if raw.len() > 64 << 20 {
        return Err("worker byte budget".into());
    }
    let request: Request = serde_json::from_slice(&raw)?;
    let response = execute(request)?;
    serde_json::to_writer(std::io::stdout().lock(), &response)?;
    Ok(())
}

fn qualify(directory: &str) -> Result<(), Box<dyn std::error::Error>> {
    // Deliberately public deterministic fixture seed. Never accepted via IPC;
    // the worker's serving API does not contain signing or key-generation jobs.
    let seed = [0x82; 32];
    let key = lean_vm::lean_sphincs::key_gen(&seed);
    let mut signatures = vec![];
    for byte in [1, 2] {
        let message = [byte; 32];
        let signature = lean_vm::lean_sphincs::sign(&seed, &message);
        signatures.push(Signature {
            claim: Claim {
                key: key.to_bytes(),
                message,
            },
            signature: signature.to_bytes().to_vec(),
        });
    }
    std::fs::create_dir_all(directory)?;
    let save =
        |name: &str, value: &dyn erased::Save| value.save(&format!("{directory}/{name}.json"));
    let xmss = qualification_xmss()?;
    if !verify_xmss(&xmss) {
        return Err("official SDK0.22 XMSS KAT rejected".into());
    }
    save("xmss", &xmss)?;
    // Write each verified stage immediately, retaining evidence on later failure.
    let a = prove(&[], &signatures[..1], None)?;
    save("direct", &a)?;
    let b = prove(&[], &signatures[1..], None)?;
    save("second", &b)?;
    let merged = prove(&[a.clone(), b], &[], None)?;
    save("merged", &merged)?;
    let pruned = prove(&[merged.clone()], &[], Some(&a.claims))?;
    save("pruned", &pruned)?;
    let mixed = prove(&[a], &signatures[1..], None)?;
    save("mixed", &mixed)?;
    let deep = prove(&[pruned.clone(), mixed.clone()], &[], Some(&pruned.claims))?;
    save("deep", &deep)?;
    for artifact in [&merged, &pruned, &mixed, &deep] {
        assert!(verify_exact(&artifact.proof, &artifact.claims));
        let digest = claims_digest(&artifact.claims)?;
        assert!(verify_header(&artifact.proof, digest, verifying_key()));
        let mut wrong = digest;
        wrong[0] ^= 1;
        assert!(!verify_header(&artifact.proof, wrong, verifying_key()));
        let mut vk = verifying_key();
        vk[0] ^= 1;
        assert!(!verify_header(&artifact.proof, digest, vk));
        let mut corrupt = artifact.proof.clone();
        let last = corrupt.len() - 1;
        corrupt[last] ^= 1;
        assert!(!verify_header(&corrupt, digest, verifying_key()));
        let mut claims = artifact.claims.clone();
        claims[0].message[0] ^= 1;
        assert!(!verify_exact(&artifact.proof, &claims));
    }
    save("signatures", &signatures)?;
    // Consensus ILs are not subject to the wrapper16-claim policy. Produce a
    // genuine17-claim proof, preserving the six original qualification stages.
    let mut wide_signatures = vec![];
    for byte in 3..20 {
        let message = [byte; 32];
        let signature = lean_vm::lean_sphincs::sign(&seed, &message);
        wide_signatures.push(Signature {
            claim: Claim {
                key: key.to_bytes(),
                message,
            },
            signature: signature.to_bytes().to_vec(),
        });
    }
    let wide = prove(&[], &wide_signatures, None)?;
    if wide.claims.len() != 17 || !verify_exact(&wide.proof, &wide.claims) {
        return Err("wide IL qualification failed".into());
    }
    save("wide", &wide)?;
    let mut output = std::fs::File::create(format!("{directory}/qualification.json"))?;
    writeln!(
        output,
        "{}",
        serde_json::json!({"profile":PROFILE,"revision":REVISION,"proof_protocol":lean_vm::PROTOCOL_VERSION,"verifying_key":verifying_key(),"native_stages":6,"negative_controls":16,"status":"passed"})
    )?;
    Ok(())
}

/// Offline qualification only: signs with the same deliberately PUBLIC seed
/// as `--qualify`, never an operator-provided secret. Not an IPC action and not
/// a wallet signing service. Allows native tests to bind the actual tx hash.
fn public_sphincs_fixture(path: &str) -> Result<(), Box<dyn std::error::Error>> {
    let input = std::fs::File::open(path)?;
    let mut bytes = Vec::new();
    input.take(4097).read_to_end(&mut bytes)?;
    if bytes.len() > 4096 {
        return Err("public fixture input budget".into());
    }
    let message: [u8; 32] = serde_json::from_slice(&bytes)?;
    let seed = [0x82; 32];
    let signature = Signature {
        claim: Claim {
            key: lean_vm::lean_sphincs::key_gen(&seed).to_bytes(),
            message,
        },
        signature: lean_vm::lean_sphincs::sign(&seed, &message)
            .to_bytes()
            .to_vec(),
    };
    serde_json::to_writer(std::io::stdout().lock(), &signature)?;
    Ok(())
}

// Tiny local serialization trait keeps the qualification writer heterogeneous.
mod erased {
    pub trait Save {
        fn save(&self, path: &str) -> Result<(), Box<dyn std::error::Error>>;
    }
    impl<T: serde::Serialize> Save for T {
        fn save(&self, path: &str) -> Result<(), Box<dyn std::error::Error>> {
            serde_json::to_writer(std::fs::File::create(path)?, self)?;
            Ok(())
        }
    }
}

fn main() {
    let args: Vec<_> = std::env::args().collect();
    let result = match args.as_slice() {
        [_, flag] if flag == "--serve-one" => serve(),
        [_, flag, directory] if flag == "--qualify" => qualify(directory),
        [_, flag, path] if flag == "--public-sphincs-fixture" => public_sphincs_fixture(path),
        _ => Err("usage: dependency8288-worker --serve-one | --qualify DIRECTORY | --public-sphincs-fixture MESSAGE_JSON".into()),
    };
    if let Err(error) = result {
        eprintln!("dependency8288-worker: {error}");
        std::process::exit(1);
    }
}
