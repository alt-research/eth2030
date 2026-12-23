import Link from 'next/link';
import LinkArrow from '@/components/ui/LinkArrow';
import scope from '@/data/official-glamsterdam.json';
import remaining from '@/data/remaining-work.json';
import { EIPS } from '@/data/eips';
import { roadmapProgress } from '@/lib/roadmap';

export default function OfficialGlamsterdamScope() {
  const { entries, counts } = roadmapProgress('glamsterdam');
  const pending = entries.filter((entry) => entry.status !== 'complete');
  return (
    <section
      id="glamsterdam-scope"
      data-official-glamsterdam="true"
      data-official-complete={counts.complete}
      data-official-total={entries.length}
      aria-label="Official Glamsterdam scope"
      className="report scope"
    >
      <div>
        <p className="report-meta mono">
          Official upgrade scope <span>{scope.reviewed}</span>
        </p>
        <h3 className="mt-2 text-lg font-bold text-eth-text">Glamsterdam</h3>
        <p className="mt-2 font-semibold">{`${counts.complete}/${entries.length} scheduled core EIPs labelled Complete`}</p>
      </div>
      <div>
        <p className="text-eth-dim">
          The official scope follows{' '}
          <a className="text-eth-teal underline" href={scope.source}>
            EIP-7773&nbsp;
            <LinkArrow />
          </a>
          . Its meta status is <strong>{scope.officialStatus}</strong>. Completion counts ETH2030
          implementation labels. Network activation and current conformance require separate checks.
        </p>
        <p
          data-current-conformance-review={remaining.currentConformanceReview.state}
          className="mt-2 text-eth-dim"
        >
          {remaining.currentConformanceReview.summary}{' '}
          <Link className="text-eth-teal underline" href="/roadmap/#remaining-work">
            Current correction reviews&nbsp;
            <LinkArrow />
          </Link>
        </p>
        {pending.length ? (
          <div className="scope-links mt-2">
            <h4>Open core entries</h4>
            {pending.map((entry) => (
              <Link key={entry.id} href={`/eips/${entry.id}/`}>
                <code>EIP-{entry.number}</code>
                <span>
                  {entry.title} ({entry.status})
                </span>
                <LinkArrow />
              </Link>
            ))}
          </div>
        ) : (
          <p className="mt-2 text-eth-dim">
            All scheduled core entries have reviewed implementation evidence.{' '}
            <Link className="text-eth-teal underline" href="/eips/eip-7495/">
              EIP-7495 independent qualification&nbsp;
              <LinkArrow />
            </Link>
          </p>
        )}
        <div className="mt-3 border-t border-(--line) pt-3">
          <h4 className="font-bold">Networking references</h4>
          <p className="text-sm text-eth-dim">These EIPs are counted separately from the scheduled core.</p>
          <div className="scope-links mt-2">
            {scope.networking.map((number) => {
              const entry = EIPS.find((item) => item.number === number);
              return (
                <Link key={number} data-official-network-eip={number} href={`/eips/eip-${number}/`}>
                  <code>EIP-{number}</code>
                  <span>{entry?.title}</span>
                  <LinkArrow />
                </Link>
              );
            })}
          </div>
          <h4 className="mt-4 font-bold">Informational references</h4>
          <p className="text-sm text-eth-dim">These references add no implementation requirements.</p>
          <div className="scope-links mt-2">
            {scope.informational.map((item) => (
              <a
                key={item.number}
                data-official-info-eip={item.number}
                href={`https://eips.ethereum.org/EIPS/eip-${item.number}`}
              >
                <code>EIP-{item.number}</code>
                <span>{item.title}</span>
                <LinkArrow />
              </a>
            ))}
          </div>
        </div>
        <p className="mt-3 text-sm text-eth-dim">
          EIP-8025 and canonical Ethereum guest research are later proposals, excluded from Glamsterdam
          progress. Other fork cards retain project planning labels.{' '}
          <a className="text-eth-teal underline" href={scope.sourceSnapshot}>
            Pinned official source&nbsp;
            <LinkArrow />
          </a>
        </p>
      </div>
    </section>
  );
}
