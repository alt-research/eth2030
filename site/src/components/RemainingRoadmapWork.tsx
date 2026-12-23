import Link from 'next/link';
import LinkArrow from '@/components/ui/LinkArrow';
import PendingStageGrid from './PendingStageGrid';
import remaining from '@/data/remaining-work.json';
import { EIPS, hegotaSources, izarDecision } from '@/data/eips';
import { GITHUB_URL } from '@/lib/constants';
import type { pendingByPhase } from '@/lib/filterEntries';
import { roadmapStatusNames } from '@/lib/roadmap';

export default function RemainingRoadmapWork({
  inventory,
}: {
  inventory: ReturnType<typeof pendingByPhase>;
}) {
  const planned = inventory.phases.flatMap(({ entries }) => entries.filter((entry) => entry.status === 'planned'));
  return (
    <section id="remaining-work" aria-labelledby="remaining-work-heading" className="report">
      <p className="mono text-eth-teal">Hegotá as of {hegotaSources.execution.date} and Izar as of {izarDecision.date}</p>
      <h2 id="remaining-work-heading" className="mt-2 text-xl font-bold text-eth-text">
        Open entries by stage
      </h2>
      <p className="mt-2 text-sm text-eth-dim">
        {inventory.total} entries without a Complete label, including long-term research.
      </p>
      <PendingStageGrid>
        {inventory.phases.map(({ id, name, entries }) => (
          <div key={id} data-pending-phase={id} data-pending-count={entries.length} className="min-w-0">
            <button type="button" popoverTarget={`pending-${id}`}>
              {name} <span>{entries.length}</span>
            </button>
            <div id={`pending-${id}`} popover="auto" role="group" aria-label={name}>
              {entries.length ? (
                <ul className="divide-y divide-(--line)">
                  {entries.map((entry) => (
                    <li key={entry.id} data-pending-entry={entry.id}>
                      <Link
                        className="flex min-h-11 items-center justify-between gap-3 py-2 text-eth-teal hover:underline"
                        href={`/eips/${entry.id}/`}
                      >
                        {entry.title}
                        <span className="whitespace-nowrap text-eth-dim">{roadmapStatusNames[entry.status]}</span>
                      </Link>
                    </li>
                  ))}
                </ul>
              ) : (
                <p className="py-3 text-eth-dim">No outstanding entries in this scope.</p>
              )}
            </div>
          </div>
        ))}
      </PendingStageGrid>
      <details className="disclosure">
        <summary>Scope and conformance reviews</summary>
        <p className="mt-2 text-sm leading-6 text-eth-dim">
          This inventory contains {inventory.total} non-complete entries across the displayed official and
          project-planning scopes. The official Glamsterdam core list has no non-complete implementation label
          in this snapshot; EIP-7495 has independent qualification evidence. EIP-8025 and canonical Ethereum
          STF research belong to later rounds; the adopted signed Gloas and FCR routes retain scoped
          completion evidence.
        </p>
        <p
          data-remaining-adopted-todos={remaining.adoptedDevelopmentTodos}
          className="mt-3 text-sm leading-7 text-eth-dim"
        >
          The development ledger reviewed on {remaining.date} lists {remaining.adoptedDevelopmentTodos} confirmed open implementation
          TODOs in that retained scope. PR #{remaining.mergedProgressPr} is merged into master.
        </p>
        <p className="mt-2 text-sm leading-6 text-eth-dim">{remaining.policy}</p>
        <div
          data-current-conformance={remaining.currentConformanceReview.state}
          className="mt-5 border-t border-(--line) pt-4"
        >
          <h3 className="text-sm font-bold text-eth-text">{remaining.currentConformanceReview.title}</h3>
          <p className="mt-2 text-sm leading-6 text-eth-dim">{remaining.currentConformanceReview.detail}</p>
          <ul className="mt-3 grid gap-3 md:grid-cols-3">
            {remaining.currentConformanceReview.reviews.map((item) => (
              <li
                key={item.id}
                data-conformance-review={item.id}
                data-state={item.state}
                className="text-sm leading-6"
              >
                <a className="text-eth-teal underline" href={item.url}>
                  {item.title}&nbsp;
                  <LinkArrow />
                </a>
                <p className="mt-1 flex flex-wrap items-baseline justify-between gap-x-3 text-eth-dim">
                  {item.state}{' '}
                  <span>
                    Target <code className="text-eth-text">{item.target}</code>
                  </span>
                </p>
              </li>
            ))}
          </ul>
          <p className="mt-3 text-sm leading-6 text-eth-dim">{remaining.currentConformanceReview.boundary}</p>
        </div>
        <div className="mt-5 border-t border-(--line) pt-4" aria-label="Current specification repair reviews">
          <h3 className="text-sm font-bold text-eth-text">Current specification repairs</h3>
          <p className="mt-2 text-sm leading-6 text-eth-dim">
            These repairs and proof extensions are merged. Their retained reviews preserve source-specific CI
            and runtime evidence; broader proof research remains later work.
          </p>
          <ul className="mt-3 grid gap-3 md:grid-cols-3">
            {remaining.specificationRepairs.map((item) => (
              <li
                key={item.id}
                data-spec-repair={item.id}
                data-target={item.target}
                className="min-w-0 border border-(--line) p-3 text-sm leading-6"
              >
                <p className="font-bold text-eth-text">{item.title}</p>
                <p className="mt-1 text-eth-dim">Target: {item.target}</p>
                <a className="text-eth-teal underline" href={item.url}>
                  {item.label}&nbsp;
                  <LinkArrow />
                </a>
              </li>
            ))}
          </ul>
          <a
            className="mt-3 inline-block text-sm text-eth-teal underline"
            href={remaining.specificationAuditUrl}
          >
            Current EIP scope and source-specific validation&nbsp;
            <LinkArrow />
          </a>
        </div>
      </details>
      <details className="disclosure">
        <summary>Later workstreams and completion criteria</summary>
        <div className="grid items-start gap-3 md:grid-cols-2" aria-label="Later-scope workstreams">
          {remaining.items.map((item) => (
            <details
              key={item.id}
              data-remaining-work={item.id}
              className="min-w-0 border border-(--line) p-4"
            >
              <summary className="cursor-pointer text-sm font-bold leading-6 text-eth-text">
                <span className="mono font-normal text-eth-teal">{item.kind}</span>
                <span className="mt-1 block text-base">{item.title}</span>
                <span className="mt-2 block text-sm font-normal leading-6 text-eth-dim">
                  {item.remaining}
                </span>
              </summary>
              <p className="mt-3 text-sm leading-6 text-eth-dim">
                <strong>Current evidence:</strong> {item.current}
              </p>
              <p className="mt-2 text-sm leading-6 text-eth-dim">
                <strong>Done when:</strong> {item.doneWhen}
              </p>
              <div className="mt-3 flex flex-wrap gap-x-3 gap-y-2 text-sm text-eth-teal">
                {item.entries.map((id) => (
                  <Link className="underline" key={id} href={`/eips/${id}/`}>
                    {EIPS.find((entry) => entry.id === id)?.title ?? id}&nbsp;
                    <LinkArrow />
                  </Link>
                ))}
              </div>
              <ul className="mt-3 text-sm leading-6 text-eth-teal">
                {item.evidence.map((path) => (
                  <li key={path}>
                    <a
                      className="break-all underline"
                      href={`${GITHUB_URL}/blob/${remaining.reviewedMaster}/${path}`}
                    >
                      {path}&nbsp;
                      <LinkArrow />
                    </a>
                  </li>
                ))}
              </ul>
            </details>
          ))}
        </div>
      </details>
      <details className="disclosure">
        <summary>Planned-only tracker entries</summary>
        <p className="mt-2 text-sm leading-6 text-eth-dim">
          These {planned.length} entries have no implementation or test paths recorded in the tracker.
        </p>
        <ul className="mt-2 grid gap-2 text-sm leading-6 text-eth-teal sm:grid-cols-2">
          {planned.map(({ id, title }) => (
            <li key={id} data-planned-work={id}>
              <Link className="underline" href={`/eips/${id}/`}>
                {title}&nbsp;
                <LinkArrow />
              </Link>
            </li>
          ))}
        </ul>
      </details>
      <p className="mt-5 text-sm leading-6 text-eth-dim">
        48h/larger-scale admission and upstream Lodestar approval remain excluded from development progress.
        Original 04 attribution remains unconfirmed. Public activation is a separate network rollout decision;
        no activation parameter is changed here.
      </p>
    </section>
  );
}
