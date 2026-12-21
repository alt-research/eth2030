// Appended only to the temporary copy of the Revision 3 routes module.
#[test]
fn public8288_operator_grants() {
    let bytes = std::fs::read(std::env::var("PUBLIC8288_ROUTES").unwrap()).unwrap();
    let cfg: Config = serde_json::from_slice(&bytes).unwrap();
    let profile = Profile::load("6").unwrap();
    let format = profile.format;
    let router = Routes::parse(&bytes, &[profile]).unwrap();
    let mut namespaces = HashSet::new();
    for tenant in cfg.tenants {
        for client in tenant.clients {
            let cert = id(&client.certificate).unwrap();
            for r in &cfg.routes {
                let key = Key {
                    region: id(&r.region).unwrap(),
                    generation: r.generation,
                    format,
                };
                let grant = router.resolve(cert, key);
                if r.name == tenant.name {
                    let access = grant.unwrap();
                    assert_eq!(
                        access.tenant.as_slice(),
                        Sha256::digest(tenant.name.as_bytes()).as_slice()
                    );
                    assert!(namespaces.insert(access.namespace));
                } else {
                    assert!(grant.is_none());
                }
                assert!(router.resolve([0; 32], key).is_none());
                assert!(
                    router
                        .resolve(
                            cert,
                            Key {
                                generation: r.generation - 1,
                                ..key
                            }
                        )
                        .is_none()
                );
                assert!(
                    router
                        .resolve(
                            cert,
                            Key {
                                format: [0; 32],
                                ..key
                            }
                        )
                        .is_none()
                );
            }
        }
    }
}

#[test]
fn public8288_coordinator_flags() {
    use clap::Parser;
    let path = std::path::PathBuf::from(std::env::var("PUBLIC8288_ROUTES").unwrap());
    let plan: serde_json::Value =
        serde_json::from_slice(&std::fs::read(path.with_file_name("plan.json")).unwrap()).unwrap();
    for service in plan["services"].as_array().unwrap() {
        let args = crate::Args::try_parse_from(
            service["argv"]
                .as_array()
                .unwrap()
                .iter()
                .map(|x| x.as_str().unwrap()),
        )
        .unwrap();
        assert_eq!(args.profiles, ["6"]);
        assert_eq!(args.backend, "cuda");
        assert!(args.region.is_none() && args.generation.is_none());
        assert_eq!(
            args.routes.unwrap(),
            std::path::PathBuf::from("routes.json")
        );
        assert!(args.peer_rate > 0 && args.gpu_slots == 1);
    }
}
