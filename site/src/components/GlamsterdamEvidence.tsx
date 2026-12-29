import { decemberUpdate } from '@/data/eips';
import scope from '@/data/official-glamsterdam.json';
import { GITHUB_URL } from '@/lib/constants';
import { developmentSnapshot as snapshot } from '@/lib/data';

export default function GlamsterdamEvidence({ rattle = false }: { rattle?: boolean }) {
  return (
    <div className="space-y-3 text-sm leading-relaxed [&_a]:text-eth-teal [&_a]:underline">
      {!rattle && (
        <p>
          <strong className="block">ETH2030 implementation tracker labels</strong>
          Complete covers the reviewed project scope. The{' '}
          <a href={`${GITHUB_URL}/blob/${snapshot.recordRevision}/${snapshot.record}`}>execution tests</a> ran
          at{' '}
          <a href={`${GITHUB_URL}/commit/${snapshot.testedRevision}`}>
            {snapshot.testedRevision.slice(0, 8)}
          </a>
          . The companion consensus client has a separate{' '}
          <a href={snapshot.companion.url}>Lighthouse revision {snapshot.companion.revision.slice(0, 8)}</a>.
          The <a href={scope.sourceSnapshot}>{scope.reviewed} scope review</a> checked specification headers.
          Current code conformance requires separate tests.
        </p>
      )}
      <p>
        <strong className="block">Network schedule</strong>
        <a href="https://blog.ethereum.org/2026/12/01/glamsterdam-hoodi-reschedule">
          Sepolia activated on 6 October 2026
        </a>
        . Hoodi was configured for 15 December 2026 at 19:12:24 UTC. The{' '}
        <a href="https://github.com/ethereum/consensus-specs/blob/b0ed6f5e2ab2394043b97d2c45f70fc1d4f79dc5/configs/mainnet.yaml#L60">
          mainnet configuration
        </a>{' '}
        sets epoch 505,600 for 26 January 2027 at 14:40:23 UTC.
      </p>
      <p>
        <strong className="block">Block gas target</strong>
        <a href="https://blog.ethereum.org/2026/12/01/glamsterdam-hoodi-reschedule">Sepolia and Hoodi</a> use
        a target of 200 million gas per block (200M). On mainnet,{' '}
        <a href="https://github.com/ChainSafe/lodestar/pull/11188">Lodestar</a>,{' '}
        <a href="https://github.com/OffchainLabs/prysm/pull/18084">Prysm</a> and{' '}
        <a href="https://github.com/Consensys-Incorporated/teku/pull/11993">Teku</a> set the same default
        target at Gloas. Operators can override it. The live mainnet limit rises gradually as proposers adopt
        the target.
      </p>
      <p>
        <a href="https://eips.ethereum.org/EIPS/eip-8261">EIP-8261</a> describes the optional schedule for
        client defaults. It is informational and falls outside the {scope.scheduledCore.length} scheduled core
        EIPs. Two core EIPs change what individual operations cost.{' '}
        <a href="https://eips.ethereum.org/EIPS/eip-8037">EIP-8037</a> prices each byte of new state.{' '}
        <a href="https://eips.ethereum.org/EIPS/eip-8038">EIP-8038</a> updates the charges for state access
        and writes.
      </p>
      <p>
        <strong className="block">Separate Gloas decision</strong>
        On 22 December, <a href={decemberUpdate}>ACDC #194</a> selected{' '}
        <a href="https://eips.ethereum.org/EIPS/eip-8560">EIP-8560</a> to suspend attester slashings until
        Izar. Proposer slashings continue. The pinned EIP-7773 list excludes this change.
      </p>
    </div>
  );
}
