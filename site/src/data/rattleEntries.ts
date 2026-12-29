// Line references in docs/EIPS.md or the EVM README at projects.ts revisions.
// An omitted count means no attributable sample in that row. Keep shared rows together.
type MatrixRow = {
  eips: number[];
  line: number;
  code?: number;
  paths?: string[];
  suite?: 'develop' | 'hegota-0';
  state?: number;
  blockchain?: number;
  update?: number;
};

export const executionRows: MatrixRow[] = [
  { eips: [7610], line: 22, code: 22, paths: ['crates/evm/src/state.rs'], suite: 'develop', state: 225, blockchain: 225 },
  { eips: [3855], line: 24, code: 24, paths: ['crates/evm/src/interpreter.rs'], suite: 'develop', state: 40, blockchain: 40 },
  { eips: [3860], line: 25, code: 25, paths: ['crates/evm/src/calls.rs'], suite: 'develop', state: 248, blockchain: 248 },
  { eips: [4895], line: 26, code: 26, paths: ['crates/chain/src/block.rs'], suite: 'develop', blockchain: 196 },
  { eips: [1153], line: 27, code: 27, paths: ['crates/evm/src/interpreter.rs'], suite: 'develop', state: 369, blockchain: 375 },
  { eips: [4788], line: 28, code: 28, paths: ['crates/chain/src/block.rs'], suite: 'develop', blockchain: 194 },
  { eips: [4844], line: 29, code: 29, paths: ['crates/chain/src/config.rs', 'crates/curves/src/kzg.rs'], suite: 'develop', state: 3295, blockchain: 6991 },
  { eips: [5656], line: 30, code: 30, paths: ['crates/evm/src/interpreter.rs'], suite: 'develop', state: 279, blockchain: 279 },
  { eips: [6780], line: 31, code: 31, paths: ['crates/evm/src/calls.rs'], suite: 'develop', state: 469, blockchain: 536 },
  { eips: [7516], line: 32, code: 32, paths: ['crates/evm/src/interpreter.rs'], suite: 'develop', state: 13, blockchain: 14 },
  { eips: [2537], line: 33, code: 33, paths: ['crates/evm/src/precompiles.rs'], suite: 'develop', state: 1986, blockchain: 1986 },
  { eips: [2935], line: 34, code: 34, paths: ['crates/chain/src/block.rs'], suite: 'develop', blockchain: 40 },
  { eips: [6110], line: 35, code: 35, paths: ['crates/chain/src/requests.rs'], suite: 'develop', blockchain: 151 },
  { eips: [7002], line: 36, code: 36, paths: ['crates/chain/src/block.rs'], suite: 'develop', blockchain: 94 },
  { eips: [7251], line: 37, code: 37, paths: ['crates/chain/src/block.rs'], suite: 'develop', blockchain: 100 },
  { eips: [7623], line: 38, code: 38, paths: ['crates/chain/src/execute.rs'], suite: 'develop', state: 972, blockchain: 972 },
  { eips: [7685], line: 39, code: 39, paths: ['crates/chain/src/requests.rs'], suite: 'develop', blockchain: 108 },
  { eips: [7691], line: 40, code: 40, paths: ['crates/chain/src/config.rs'] },
  { eips: [7702], line: 41, code: 41, paths: ['crates/chain/src/execute.rs'], suite: 'develop', state: 1100, blockchain: 1210 },
  { eips: [7594], line: 42, code: 42, paths: ['crates/chain/src/execute.rs', 'crates/curves/src/kzg.rs'], suite: 'develop', state: 10, blockchain: 12 },
  { eips: [7825], line: 44, code: 44, paths: ['crates/chain/src/execute.rs'], suite: 'develop', state: 40, blockchain: 44 },
  { eips: [7918], line: 47, code: 47, paths: ['crates/chain/src/config.rs'], suite: 'develop', blockchain: 115 },
  { eips: [7939], line: 49, code: 49, paths: ['crates/evm/src/interpreter.rs'], suite: 'develop', state: 598, blockchain: 599 },
  { eips: [152], line: 57, code: 164, paths: ['crates/evm/src/precompiles.rs'], suite: 'develop', state: 585, blockchain: 585 },
  { eips: [196], line: 58, code: 158, paths: ['crates/evm/src/precompiles.rs'], suite: 'develop', state: 20, blockchain: 20 },
  { eips: [197], line: 59, code: 158, paths: ['crates/evm/src/precompiles.rs'], suite: 'develop', state: 10, blockchain: 10 },
  { eips: [1559], line: 63, code: 171, paths: ['crates/chain/src/header.rs'], suite: 'develop', state: 5, blockchain: 5 },
  { eips: [2929], line: 64, code: 170, paths: ['crates/evm/src/calls.rs'], suite: 'develop', state: 5, blockchain: 184 },
  { eips: [2930], line: 65, code: 169, paths: ['crates/chain/src/transaction.rs'], suite: 'develop', state: 2665, blockchain: 2665 },
  { eips: [2780], line: 92, code: 92, paths: ['crates/chain/src/execute.rs'], suite: 'hegota-0', state: 608, blockchain: 653 },
  { eips: [7708], line: 93, code: 93, paths: ['crates/evm/src/calls.rs'], suite: 'hegota-0', state: 203, blockchain: 213 },
  { eips: [7778], line: 94, code: 94, paths: ['crates/chain/src/execute.rs'], suite: 'hegota-0', state: 1, blockchain: 239 },
  { eips: [7843], line: 95, code: 95, paths: ['crates/evm/src/interpreter.rs'], suite: 'hegota-0', state: 50, blockchain: 57 },
  { eips: [7928], line: 96, code: 96, paths: ['crates/evm/src/accesses.rs'], suite: 'hegota-0', state: 182, blockchain: 2607 },
  { eips: [7954], line: 97, code: 97, paths: ['crates/evm/src/lib.rs'], suite: 'hegota-0', state: 136, blockchain: 163 },
  { eips: [7976, 7981], line: 98, code: 98, paths: ['crates/chain/src/execute.rs'], suite: 'hegota-0', state: 1268, blockchain: 1283 },
  { eips: [7997], line: 99, suite: 'hegota-0', state: 114, blockchain: 121 },
  { eips: [8024], line: 100, code: 100, paths: ['crates/evm/src/interpreter.rs'], suite: 'hegota-0', state: 860, blockchain: 866 },
  { eips: [8037], line: 101, code: 101, paths: ['crates/evm/src/gas.rs'], suite: 'hegota-0', state: 993, blockchain: 1695 },
  { eips: [8038], line: 102, code: 102, paths: ['crates/evm/src/interpreter.rs', 'crates/evm/src/gas.rs'], suite: 'hegota-0', state: 602, blockchain: 613 },
  { eips: [8246], line: 103, code: 103, paths: ['crates/evm/src/calls.rs'], suite: 'hegota-0', state: 24, blockchain: 1327 },
  { eips: [8282], line: 104, code: 104, paths: ['crates/chain/src/block.rs'], suite: 'hegota-0', blockchain: 361 },
  { eips: [7805], line: 105, code: 105, paths: ['crates/chain/src/listed.rs'] },
  { eips: [7851], line: 106, code: 106, paths: ['crates/evm/src/frames.rs'], update: 119, suite: 'hegota-0', state: 871, blockchain: 1063 },
  { eips: [8141], line: 107, code: 107, paths: ['crates/chain/src/frames.rs', 'crates/evm/src/frames.rs', 'crates/sphincs/src/lib.rs'], update: 120, suite: 'hegota-0', state: 1794, blockchain: 1856 },
  { eips: [8151], line: 108, code: 108, paths: ['crates/evm/src/calls.rs'], update: 126, suite: 'hegota-0', state: 845, blockchain: 850 },
  { eips: [8483], line: 109, code: 109, paths: ['crates/chain/src/block.rs'], update: 128, suite: 'hegota-0', blockchain: 138 },
  { eips: [8163], line: 127 },
  { eips: [150], line: 151, code: 151, paths: ['crates/evm/src/gas.rs'] },
  { eips: [170], line: 155, code: 155, paths: ['crates/evm/src/calls.rs'] },
  { eips: [1108, 2200], line: 165, code: 165, paths: ['crates/evm/src/gas.rs'] },
  { eips: [2718], line: 169, code: 169, paths: ['crates/chain/src/transaction.rs'] },
  { eips: [3529], line: 172, code: 172, paths: ['crates/evm/src/gas.rs'] },
];

export const consensusRows: MatrixRow[] = [
  { eips: [4895], line: 11, code: 11, paths: ['crates/transition/src/withdrawals.rs'] },
  { eips: [4788], line: 12, code: 12, paths: ['crates/transition/src/payload.rs', 'crates/payload_hash/src/header.rs'] },
  { eips: [4844], line: 13, code: 13, paths: ['crates/sidecars/src', 'crates/kzg/src'] },
  { eips: [6110], line: 17, code: 17, paths: ['crates/transition/src/requests.rs'] },
  { eips: [7002], line: 18, code: 18, paths: ['crates/transition/src/requests.rs'] },
  { eips: [7251], line: 19, code: 19, paths: ['crates/transition/src/requests.rs', 'crates/transition/src/registry.rs'] },
  { eips: [7549], line: 20, code: 20, paths: ['crates/transition/src/attestations.rs'] },
  { eips: [7685], line: 21, code: 21, paths: ['crates/transition/src/payload.rs'] },
  { eips: [7691], line: 22, code: 22, paths: ['crates/types/src/spec.rs'] },
  { eips: [7594], line: 23, code: 23, paths: ['crates/sidecars/src', 'crates/kzg/src'] },
  { eips: [7688, 7916], line: 27, code: 27, paths: ['crates/ssz/src/merkle.rs'] },
  { eips: [7732], line: 28, code: 28, paths: ['crates/transition/src/builders.rs', 'crates/fork_choice/src/payloads.rs', 'crates/gossip/src/payloads.rs', 'crates/produce/src/block.rs', 'bin/validator/src/payload_committee.rs'] },
  { eips: [7843], line: 29, code: 29, paths: ['crates/payload_hash/src/header.rs'] },
  { eips: [8045], line: 30, code: 30, paths: ['crates/transition/src/committees.rs'] },
  { eips: [8061], line: 31, code: 31, paths: ['crates/transition/src/exits.rs'] },
  { eips: [8282], line: 33, code: 33, paths: ['crates/transition/src/builders.rs'] },
  { eips: [8015], line: 34, code: 34, paths: ['crates/transition/src/epoch.rs', 'crates/transition/src/upgrade.rs'] },
  { eips: [8365], line: 35, code: 35, paths: ['crates/transition/src/deposits.rs'] },
  { eips: [8483], line: 36, code: 36, paths: ['crates/transition/src/registrations.rs'] },
  { eips: [8558], line: 56, code: 56, paths: ['crates/transition/src/orbit.rs', 'crates/fork_choice/src/payloads.rs'] },
  { eips: [8070], line: 73, code: 73, paths: ['crates/engine/src/calls.rs', 'bin/beacon/src/execution.rs'] },
];

export const vmRows: MatrixRow[] = [
  { eips: [7702], line: 60 },
  { eips: [2935, 4788, 7002, 7251, 7928, 8282], line: 104 },
  { eips: [6110, 7685], line: 116 },
  { eips: [2537], line: 203 },
  { eips: [8037], line: 216 },
  { eips: [8038], line: 217 },
  { eips: [2780], line: 218 },
  { eips: [7976, 7981], line: 219 },
  { eips: [7778], line: 220 },
  { eips: [7708], line: 221 },
  { eips: [8246], line: 222 },
  { eips: [7843, 8024], line: 223 },
  { eips: [7954], line: 224 },
  { eips: [2929], line: 238 },
];
