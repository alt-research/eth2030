import { clientCatalogue, type ClientRecord } from '../lib/clientCatalogue.ts';
import { cppSamples } from './cppRuns.ts';

type RecordPath = ClientRecord<'cpp'>;
const el = (number: number, path: string, scope: string, supporting?: string,
  references?: RecordPath['references']): RecordPath =>
  ({ number, project: 'eth-cpp', path, scope, supporting, references });
const cl = (number: number, path: string, scope: string, supporting?: string): RecordPath =>
  ({ number, project: 'eth-cl-cpp', path, scope, supporting });

export const cppRecords = [
  cl(3076, 'src/validator.cpp#L94-L170', 'Reads and writes version 5 slashing histories. The adapter stores minimal history in memory.'),
  cl(4881, 'src/validator.cpp#L9-L42', 'Restores and checks a deposit frontier and creates snapshots. Endpoint coverage remains unverified.'),
  el(7594, 'src/blobs.cpp#L307-L341', 'Recovers blob bytes from cells and checks redundant columns.'),
  cl(7594, 'src/node.cpp#L342-L360', 'Checks selected data columns when the column verifier is enabled. Results depend on the requested columns.'),
  el(7934, 'src/block.cpp#L387-L393', 'Enforces the 8 MiB encoded block cap from Osaka in block decoding and construction.', 'src/execute.cpp#L478-L481'),
  cl(7732, 'src/rules_builders.inc#L172-L206', 'Checks the builder, parent, slot and self-build conditions on a payload bid.'),
  el(7928, 'src/execute.cpp#L455-L461', 'Builds the access list, enforces the applicable budget and checks its header commitment. Hegotá devnet 1 has an additional allowance.', 'src/execute.cpp#L476-L491'),
  el(8282, 'src/execute.cpp#L97-L104', 'Includes builder deposit and exit queues in the native Bogotá request loop.', 'src/execute.cpp#L437-L442'),
  cl(8282, 'src/rules_builders.inc#L73-L127', 'Processes builder deposits and exits in the beacon state.', 'src/rules_payload.inc#L146-L151'),
  el(8070, 'src/cells.hpp#L6-L23', 'Tracks custody bits and merges partial blob cells in the peer cache. Sampling policy needs separate review.', 'src/cells.cpp#L108-L167'),
  el(7805, 'src/inclusion.cpp#L85-L150', 'Checks candidate transactions against the pre-withdrawal state, remaining gas and payload size.'),
  cl(7805, 'src/network.cpp#L223-L257', 'The builder accepts supplied inclusion lists. Historical V6 imports send an empty list. Live committee enforcement remains unverified.', 'src/network.cpp#L384-L413'),
  el(7851, 'include/orbit_vouch.hpp#L131-L141', 'Applies pending delegations after a successful frame.', 'src/frame.cpp#L827-L842'),
  el(8141, 'src/frame.cpp#L95-L191', 'The native client decodes and executes type 6 frame transactions under Hegotá devnet 1 rules. It uses the earlier RLP signing message. The 30 December draft introduced SSZ tree hashes.', 'src/execute.cpp#L350-L374', [
    ['Revised signing rules', 'https://github.com/ethereum/EIPs/blob/7e9692c7af4ce1a83de5d62e9716bac94f24c732/EIPS/eip-8141.md?plain=1#L452-L478'],
  ]),
  el(8151, 'include/orbit_evm.hpp#L69-L114', 'Applies account-code checks to the ecRecover result on the native path.'),
  el(8483, 'src/execute.cpp#L97-L104', 'The Bogotá request loop uses the registration contracts deployed on Hegotá devnet 1. Both addresses differ from the 29 December draft.', 'src/execute.cpp#L437-L442', [
    ['Devnet contracts', 'https://github.com/ethpandaops/ethereum-devnets/blob/4d5921e0eba8378b0de957a87b760f318d22498c/networks/hegota/devnet-1/config/network-config/genesis.json#L904-L913'],
    ['Revised registration addresses', 'https://github.com/ethereum/EIPs/blob/7e9692c7af4ce1a83de5d62e9716bac94f24c732/EIPS/eip-8483.md?plain=1#L48-L62'],
  ]),
  cl(8483, 'src/rules_registrations.inc#L53-L131', 'Processes validator and builder registrations under Heze rules. The earlier devnet profile has different lengths.', 'src/rules_payload.inc#L154-L159'),
  el(8565, 'include/orbit_vouch.hpp#L193-L209', 'Implements the VOUCH instruction and consults the transaction journal during account recovery.', 'include/orbit_evm.hpp#L100-L113'),
  cl(8530, 'src/izar.cpp#L140-L150', 'Checks one XMSS signature per attester with signature checks enabled.', 'src/izar.cpp#L73-L95'),
  cl(8558, 'src/rules_orbit.inc#L29-L99', 'Selects a core set and samples eligible validators outside the core for the rotating attesting set.'),
];

export const cppCatalogue = clientCatalogue('cpp', cppRecords, cppSamples);
