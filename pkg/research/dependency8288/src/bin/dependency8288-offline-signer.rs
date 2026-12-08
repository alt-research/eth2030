//! Offline devnet wallet helper. This binary has no IPC/server/proving mode.
//! Keys arrive only through its private stdin pipe, never process arguments.
use eth2030_dependency8288_worker::{Claim, Signature};
use std::io::{Read, Write};

fn run(
    action: &str,
    input: &mut [u8],
    output: impl Write,
) -> Result<(), Box<dyn std::error::Error>> {
    let expected = match action {
        "public-key" => 32,
        "sign" => 64,
        _ => return Err("expected public-key or sign".into()),
    };
    if input.len() != expected {
        return Err("wrong offline input length".into());
    }
    let mut seed: [u8; 32] = input[..32].try_into()?;
    let key = lean_vm::lean_sphincs::key_gen(&seed).to_bytes();
    let result = if action == "public-key" {
        serde_json::to_writer(output, &key)
    } else {
        let message: [u8; 32] = input[32..].try_into()?;
        let signature = lean_vm::lean_sphincs::sign(&seed, &message);
        serde_json::to_writer(
            output,
            &Signature {
                claim: Claim { key, message },
                signature: signature.to_bytes().to_vec(),
            },
        )
    };
    seed.fill(0);
    input.fill(0);
    std::hint::black_box(&seed);
    result?;
    Ok(())
}

fn main() {
    let args: Vec<_> = std::env::args().collect();
    let result = (|| -> Result<(), Box<dyn std::error::Error>> {
        let [_, action] = args.as_slice() else {
            return Err(
                "usage: dependency8288-offline-signer public-key | sign (binary private stdin)"
                    .into(),
            );
        };
        if action == "--help" {
            println!(
                "dependency8288-offline-signer public-key | sign (binary private stdin; never network IPC)"
            );
            return Ok(());
        }
        let mut bytes = Vec::new();
        std::io::stdin().lock().take(65).read_to_end(&mut bytes)?;
        run(action, &mut bytes, std::io::stdout().lock())
    })();
    if result.is_err() {
        // Do not echo potentially sensitive input or deserializer errors.
        eprintln!("offline signing failed: invalid action/input or unavailable output");
        std::process::exit(1);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn strict_offline_actions_and_lengths() {
        for action in [
            "public-key",
            "sign",
            "--serve-one",
            "--serve-framed-v1",
            "prove",
        ] {
            for length in [0, 31, 33, 63, 65, 128] {
                assert!(run(action, &mut vec![1; length], Vec::new()).is_err());
            }
        }
    }
    #[test]
    fn genuine_key_message_binding_and_cleared_input() {
        let mut input = [0x38; 64]; // Public unit-test seed, never operator entropy.
        let message: [u8; 32] = input[32..].try_into().unwrap();
        let mut output = Vec::new();
        run("sign", &mut input, &mut output).unwrap();
        assert_eq!(input, [0; 64]);
        let signed: Signature = serde_json::from_slice(&output).unwrap();
        assert_eq!(signed.claim.message, message);
        let key = lean_vm::lean_sphincs::LeanSphincsPublicKey::from_bytes(&signed.claim.key);
        let bytes = signed.signature.as_slice().try_into().unwrap();
        let signature = lean_vm::lean_sphincs::LeanSphincsSignature::from_bytes(bytes);
        assert!(lean_vm::lean_sphincs::verify(&key, &message, &signature));
        let mut wrong = message;
        wrong[0] ^= 1;
        assert!(!lean_vm::lean_sphincs::verify(&key, &wrong, &signature));
        let mut seed = [0x38; 32];
        let mut public = Vec::new();
        run("public-key", &mut seed, &mut public).unwrap();
        assert_eq!(seed, [0; 32]);
        assert_eq!(
            serde_json::from_slice::<[u8; 32]>(&public).unwrap(),
            signed.claim.key
        );
    }
}
