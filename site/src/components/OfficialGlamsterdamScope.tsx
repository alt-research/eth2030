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
        <p className="mono text-eth-teal">Official upgrade scope · {scope.reviewed}</p>
        <h3 className="mt-2 text-lg font-bold text-eth-text">{`Glamsterdam · ${counts.complete}/${entries.length} scheduled core EIPs labelled Complete`}</h3>
      </div>
      <div>
        <p className="text-eth-dim">
          Scope:{' '}
          <a className="text-eth-teal underline" href={scope.source}>
            EIP-7773&nbsp;<LinkArrow />
          </a>{' '}
          · official meta status: {scope.officialStatus}. Completion counts ETH2030 implementation labels, not
          Ethereum network activation or a new conformance measurement.
        </p>
        <p
          data-current-conformance-review={remaining.currentConformanceReview.state}
          className="mt-2 text-eth-dim"
        >
          {remaining.currentConformanceReview.summary}{' '}
          <Link className="text-eth-teal underline" href="/roadmap/#remaining-work">
            Current correction reviews&nbsp;<LinkArrow />
          </Link>
        </p>
        {pending.length ? (
          <p className="mt-2 text-eth-dim">
            Open core label:{' '}
            {pending.map((entry) => (
              <Link key={entry.id} className="text-eth-teal underline" href={`/eips/${entry.id}/`}>
                EIP-{entry.number} · {entry.title} ({entry.status})&nbsp;<LinkArrow />
              </Link>
            ))}
          </p>
        ) : (
          <p className="mt-2 text-eth-dim">
            All scheduled core entries have reviewed implementation evidence.{' '}
            <Link className="text-eth-teal underline" href="/eips/eip-7495/">
              EIP-7495 independent qualification&nbsp;<LinkArrow />
            </Link>
          </p>
        )}
        <div className="mt-3 border-t border-(--line) pt-3">
          <p className="font-bold text-eth-text">
            Networking references · separate from the core denominator
          </p>
          <div className="mt-1 flex flex-wrap gap-x-4 gap-y-1">
            {scope.networking.map((number) => {
              const entry = EIPS.find((item) => item.number === number);
              return (
                <Link
                  key={number}
                  data-official-network-eip={number}
                  className="text-sm text-eth-teal underline"
                  href={`/eips/eip-${number}/`}
                >
                  EIP-{number} · {entry?.title}&nbsp;<LinkArrow />
                </Link>
              );
            })}
          </div>
          <p className="mt-3 font-bold text-eth-text">
            Informational references · not implementation requirements
          </p>
          <div className="mt-1 flex flex-wrap gap-x-4 gap-y-1">
            {scope.informational.map((item) => (
              <a
                key={item.number}
                data-official-info-eip={item.number}
                className="text-sm text-eth-teal underline"
                href={`https://eips.ethereum.org/EIPS/eip-${item.number}`}
              >
                EIP-{item.number} · {item.title}&nbsp;<LinkArrow />
              </a>
            ))}
          </div>
        </div>
        <p className="mt-3 text-sm text-eth-dim">
          EIP-8025 and canonical Ethereum guest research are later proposals, excluded from Glamsterdam
          progress. Other fork cards retain project planning labels.{' '}
          <a className="text-eth-teal underline" href={scope.sourceSnapshot}>
            Pinned official source&nbsp;<LinkArrow />
          </a>
        </p>
      </div>
    </section>
  );
}
