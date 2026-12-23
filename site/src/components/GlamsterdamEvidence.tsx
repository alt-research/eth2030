import { decemberUpdate } from '@/data/eips';
import scope from '@/data/official-glamsterdam.json';
import { GITHUB_URL } from '@/lib/constants';
import { developmentSnapshot as snapshot } from '@/lib/data';

export default function GlamsterdamEvidence() {
  return (
    <div className="space-y-3 text-sm leading-relaxed [&_a]:text-eth-teal [&_a]:underline">
      <p>
        <strong className="block">ETH2030 implementation tracker labels</strong>
        Complete covers the reviewed project scope.
        The <a href={`${GITHUB_URL}/blob/${snapshot.recordRevision}/${snapshot.record}`}>execution tests</a>{' '}
        ran at <a href={`${GITHUB_URL}/commit/${snapshot.testedRevision}`}>{snapshot.testedRevision.slice(0, 8)}</a>.
        The companion consensus client has a separate{' '}
        <a href={snapshot.companion.url}>Lighthouse revision {snapshot.companion.revision.slice(0, 8)}</a>.
        The <a href={scope.sourceSnapshot}>{scope.reviewed} scope review</a> checked specification
        headers. Current code conformance requires separate tests.
      </p>
      <p>
        <strong className="block">Network schedule</strong>
        <a href="https://blog.ethereum.org/2026/12/01/glamsterdam-hoodi-reschedule">Sepolia activated on 6 October 2026</a>.
        Hoodi was configured for 15 December 2026 at 19:12:24 UTC.
        The <a href="https://github.com/ethereum/consensus-specs/blob/b0ed6f5e2ab2394043b97d2c45f70fc1d4f79dc5/configs/mainnet.yaml#L60">mainnet configuration</a>{' '}
        sets epoch 505,600 for 26 January 2027 at 14:40:23 UTC.
      </p>
      <p>
        <strong className="block">Separate Gloas decision</strong>
        On 22 December, <a href={decemberUpdate}>ACDC #194</a> selected{' '}
        <a href="https://eips.ethereum.org/EIPS/eip-8560">EIP-8560</a> to suspend attester slashings
        until Izar. Proposer slashings continue. The pinned EIP-7773 list excludes this change.
      </p>
    </div>
  );
}
