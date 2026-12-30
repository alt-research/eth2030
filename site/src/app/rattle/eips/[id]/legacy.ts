// Published by #240 (e8650525) and retired when the Rattle catalogue became independent.
// Keep this snapshot separate from future Go additions and removals.
export const retiredIds = new Set([
  'eip-1186', 'eip-3540', 'eip-4337', 'eip-4444', 'eip-4762', 'eip-6404', 'eip-7069', 'eip-7212',
  'eip-7480', 'eip-7495', 'eip-7547', 'eip-7620', 'eip-7698', 'eip-7701', 'eip-7706', 'eip-7742',
  'eip-7745', 'eip-7807', 'eip-7864', 'eip-7885', 'eip-7898', 'eip-7904', 'eip-7906', 'eip-7932',
  'eip-7975', 'eip-7997', 'eip-7999', 'eip-8025', 'eip-8051', 'eip-8077', 'eip-8079', 'eip-8136',
  'eip-8159', 'eip-8163', 'eip-8189', 'eip-8198', 'eip-8250', 'eip-8272', 'eip-8288', 'eip-8411',
  'feature-1-eth-includers', 'feature-1-round-finality', 'feature-51-attack-recovery',
  'feature-attester-proposer-separation', 'feature-attester-stake-cap', 'feature-blob-streaming',
  'feature-block-in-blobs', 'feature-canonical-zkvm', 'feature-cl-shielded-pool',
  'feature-decentralized-state', 'feature-decoupled-consensus',
  'feature-distributed-blob-reconstruction', 'feature-distributed-block-building',
  'feature-encrypted-mempool', 'feature-endgame-finality', 'feature-endgame-state',
  'feature-ethp2p-unification', 'feature-evm-asm-canonical-quest',
  'feature-evmify-long-tail-precompiles', 'feature-fast-confirmation',
  'feature-fast-payload-broadcast', 'feature-gas-futures', 'feature-gigagas-l1', 'feature-lean-crypto',
  'feature-lean-sphincs-pq-transactions', 'feature-leancl-stf', 'feature-leanda-pq-sampling',
  'feature-leanpcs-frames', 'feature-leanvm-pq-proofs', 'feature-leanxmss-pq-attestations',
  'feature-mandatory-proofs', 'feature-modernized-beacon-state', 'feature-payload-chunking',
  'feature-payload-sampling', 'feature-pq-blobs', 'feature-pqc-suite', 'feature-proof-aggregation',
  'feature-proofs-of-custody', 'feature-pureth-purges', 'feature-quick-slots',
  'feature-real-time-cl-asm-proofs', 'feature-remove-blob-transactions', 'feature-return-1m-attesters',
  'feature-secret-proposers', 'feature-sharded-mempool', 'feature-short-dated-blob-futures',
  'feature-ssf', 'feature-state-asm', 'feature-tapered-issuance-burn', 'feature-tech-debt-reset',
  'feature-teragas-l2', 'feature-transaction-assertions', 'feature-validity-only-partial-state',
  'feature-variable-size-blobs', 'feature-vdf-randomness', 'feature-wormholes',
]);

// Run before hydration. Preserve filters but drop fragments from the old detail.
export const trackerRedirect = `(function(){
  var url = new URL('/rattle/eips/', location.href);
  url.search = location.search;
  url.searchParams.delete('impl');
  location.replace(url.href);
})()`;
