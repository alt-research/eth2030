import { catalogue, proposal } from '../lib/catalogue.ts';
import type { BloodProjectId } from './projects';

// One row per reviewed code path. Never attribute a fork-wide test count to a row.
type RecordPath = {
  number: number;
  project: BloodProjectId;
  path: string;
  scope: string;
};
const el = (number: number, path: string, scope: string): RecordPath =>
  ({ number, project: 'eth-blood', path, scope });
const cl = (number: number, path: string, scope: string): RecordPath =>
  ({ number, project: 'eth-cl-blood', path, scope });

// Only these two conformance suites have a direct, reviewed EIP-to-result mapping.
const samples: Partial<Record<number, { count: number; suite: string; runner: string }>> = {
  3076: { count: 38, suite: 'slashing protection interchange v5.3.0', runner: 'slashing.blood' },
  4881: { count: 512, suite: 'EIP-4881 deposit tree', runner: 'networks.blood#L81' },
};

export const bloodRecords = [
  el(2780, 'vendor/evm/tx.blood#L125', 'Calculates the intrinsic cost from the resources a transaction uses.'),
  el(7708, 'vendor/evm/world.blood#L674', 'Records transfers of ether in the execution logs.'),
  el(7778, 'pkg/chain/execute.blood#L158', 'Accounts for block gas separately from transaction refunds.'),
  el(7843, 'vendor/evm/run.blood#L1186', 'Exposes the beacon slot number through the SLOTNUM instruction.'),
  el(7928, 'pkg/chain/execute.blood#L302-L305', 'Checks the reconstructed access list against the header hash and the block limit.'),
  el(7954, 'vendor/evm/gas.blood#L31', 'Selects the contract size limit for the active fork.'),
  el(7976, 'vendor/evm/tx.blood#L125', 'Includes calldata bytes when calculating the gas floor.'),
  el(7981, 'vendor/evm/tx.blood#L125', 'Charges for the encoded addresses and storage keys in the transaction access list.'),
  el(8024, 'vendor/evm/run.blood#L1186', 'Handles the extended DUPN, SWAPN and EXCHANGE instructions.'),
  el(8037, 'vendor/evm/run.blood#L1144', 'Meters new storage separately when SSTORE creates state.'),
  el(8038, 'vendor/evm/gas.blood#L16', 'Prices the first access to an account under Amsterdam rules.'),
  el(8246, 'vendor/evm/world.blood#L497', 'Handles the balance of a contract that calls SELFDESTRUCT.'),
  el(8282, 'pkg/chain/execute.blood#L205-L211', 'Collects builder deposit and exit requests from the execution queues.'),
  cl(8282, 'pkg/transition/builders.blood#L105-L146', 'Processes builder deposit and exit requests in the beacon state.'),
  cl(3076, 'pkg/slashing_protection/interchange.blood', 'Reads and writes slashing protection records for moving validator keys between clients.'),
  cl(4881, 'pkg/produce/deposit_tree.blood', 'Rebuilds the deposit tree from a snapshot. This review covers the tree only, not the Beacon API endpoint.'),
  cl(7688, 'pkg/types/shape.blood#L12', 'Selects progressive list shapes for Gloas while retaining earlier fork limits.'),
  cl(7732, 'pkg/fork_choice/payloads.blood', 'Tracks payloads and votes separately from beacon blocks in fork choice.'),
  cl(7805, 'pkg/engine/calls.blood#L93', 'Encodes listed transactions in the Engine API request. This covers the interface only.'),
  cl(7916, 'pkg/ssz/merkle.blood#L69', 'Computes tree roots for progressive SSZ lists.'),
  cl(8141, 'pkg/payload_hash/check.blood#L52-L83', 'Reads blob references from frame transactions. The consensus client does not execute the frames.'),
  cl(8483, 'pkg/transition/registrations.blood#L18-L68', 'Processes post-quantum material registrations for validators and builders under Heze rules.'),
  cl(8558, 'pkg/transition/epoch_votes.blood#L48', 'Counts votes from the core and rotating attesting sets in the Izar draft.'),
];

function entry(number: number) {
  const records = bloodRecords.filter((record) => record.number === number);
  const projects = [...new Set(records.map((record) => record.project))];
  return {
    ...proposal(number, projects.includes('eth-blood'), projects.includes('eth-cl-blood')),
    view: 'blood' as const,
    projects,
    records,
    sample: samples[number],
  };
}

export type BloodEntry = ReturnType<typeof entry>;
export const bloodCatalogue = catalogue([...new Set(bloodRecords.map((r) => r.number))].map(entry));
