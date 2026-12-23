import LinkArrow from '@/components/ui/LinkArrow';
import { developmentSnapshot } from '@/lib/data';
import { GITHUB_URL } from '@/lib/constants';

export default function DevelopmentProgress() {
  const snapshot = developmentSnapshot;
  return (
    <aside aria-label="Verified development progress" className="report">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="report-meta mono">
            Merged development progress <span>{snapshot.date}</span>
          </p>
          <h3 className="mt-2 text-lg font-bold text-eth-text">{snapshot.title}</h3>
        </div>
        <a href={`${GITHUB_URL}/pull/${snapshot.pullRequest}`} className="text-sm text-eth-teal underline">
          Merged PR #{snapshot.pullRequest}&nbsp;<LinkArrow />
        </a>
      </div>
      <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {snapshot.milestones.map((item) => (
          <div key={item.title}>
            <p className="text-sm text-eth-dim">{item.title}</p>
            <p className="mt-1 text-base font-bold text-eth-teal">{item.value}</p>
            <p className="mt-2 text-sm leading-6 text-eth-dim">{item.detail}</p>
          </div>
        ))}
      </div>
      <p className="mt-5 text-sm leading-6 text-eth-dim">{snapshot.boundary}</p>
      <p className="mt-3 text-sm leading-6 text-eth-dim">
        {snapshot.currentCampaign.detail}{' '}
        <a
          className="text-eth-teal underline"
          href={`${GITHUB_URL}/blob/${snapshot.reviewRevision}/${snapshot.currentCampaign.record}`}
        >
          Current tuple evidence&nbsp;<LinkArrow />
        </a>
      </p>
      <div className="mt-3 flex flex-wrap gap-4 text-sm text-eth-teal">
        {snapshot.currentCampaign.reviews.map((number) => (
          <a key={number} className="underline" href={`${GITHUB_URL}/pull/${number}`}>
            Merged EL PR #{number}&nbsp;<LinkArrow />
          </a>
        ))}
      </div>
      <div className="mt-4 border-t border-(--line) pt-4">
        <h4 className="text-sm font-bold text-eth-text">Development checks</h4>
        <p data-development-complete="true" className="mt-2 text-sm leading-6 text-eth-dim">
          {snapshot.development.detail}
        </p>
        <p
          data-active-development-todos={snapshot.development.activeTodos}
          className="text-sm leading-6 text-eth-dim"
        >
          Active development TODOs: {snapshot.development.activeTodos}
        </p>
        <ul className="mt-3 grid gap-4 md:grid-cols-2">
          {snapshot.gates.map((gate) => (
            <li key={gate.id} data-gate={gate.id} data-state={gate.state} className="text-sm leading-6">
              <p className="flex flex-wrap items-baseline justify-between gap-x-3 font-bold text-eth-text">
                {gate.title} <span className="mono text-eth-teal">{gate.state}</span>
              </p>
              <p className="text-eth-dim">{gate.detail}</p>
              {'url' in gate && (
                <a className="text-eth-teal underline" href={gate.url}>
                  Current evidence&nbsp;<LinkArrow />
                </a>
              )}
            </li>
          ))}
        </ul>
      </div>
      <div
        role="region"
        aria-label="Deferred acceptance outside development progress"
        className="mt-4 border-t border-(--line) pt-4 text-sm leading-6"
      >
        <h4 className="font-bold text-eth-text">Deferred acceptance</h4>
        <p className="text-eth-dim">These items are excluded from development progress.</p>
        <ul className="mt-3 grid gap-4 md:grid-cols-2">
          {snapshot.deferredAcceptance.map((item) => (
            <li key={item.id} data-deferred={item.id} data-counted-in-progress="false">
              <p className="font-bold text-eth-text">{item.title}</p>
              <p className="text-eth-dim">{item.detail}</p>
              {'url' in item && (
                <a className="text-eth-teal underline" href={item.url}>
                  Upstream record&nbsp;<LinkArrow />
                </a>
              )}
            </li>
          ))}
        </ul>
      </div>
      <div
        role="region"
        aria-label="Separate public-network rollout decision"
        data-rollout-counted-in-progress="false"
        className="mt-4 border-t border-(--line) pt-4 text-sm leading-6"
      >
        <h4 className="font-bold text-eth-text">{snapshot.rollout.title}</h4>
        <p className="text-eth-dim">{snapshot.rollout.detail}</p>
      </div>
      <div className="mt-4 border-t border-(--line) pt-4 text-sm leading-6">
        <p className="font-bold text-eth-teal">{snapshot.followUp.title}</p>
        <p className="mt-1 text-eth-dim">{snapshot.followUp.detail}</p>
        <div className="mt-2 flex flex-wrap gap-4 text-eth-teal">
          {snapshot.followUp.reviews.map((number) => (
            <a key={number} className="underline" href={`${GITHUB_URL}/pull/${number}`}>
              PR #{number}&nbsp;<LinkArrow />
            </a>
          ))}
          <a className="underline" href={`${GITHUB_URL}/commit/${snapshot.followUp.revision}`}>
            Reviewed source {snapshot.followUp.revision.slice(0, 8)}&nbsp;<LinkArrow />
          </a>
        </div>
      </div>
      <div
        data-extension-progress="reviewed"
        className="mt-4 border-t border-(--line) pt-4 text-sm leading-6"
      >
        <h4 className="font-bold text-eth-text">FCR and real-proof extension reviews</h4>
        <p className="mt-2 text-eth-dim">
          Signed CL FCR feeds native Engine safeBlockHash; durable announcements and mixed-root vote isolation
          are implemented. Real RV32IM receipts bind the complete execution statement and reach native
          asynchronous prove/verify RPC. EL #155/#156 are merged into master; Lighthouse #17 is merged into
          eth2030 after all 27 suite checks and local-testnet.
        </p>
        <p className="mt-2 text-eth-dim">
          Current Glamsterdam scope follows the twenty officially scheduled core EIPs in EIP-7773. EIP-7495
          now has independently qualified schemas, bytes and stable proofs in PR159. EIP-8025 and the
          canonical Ethereum STF guest are later research, excluded from that denominator. The real program
          proof and fixed-output STF adapter do not establish an Ethereum STF guest.
        </p>
        <div className="mt-2 flex flex-wrap gap-4 text-eth-teal">
          <a className="underline" href={`${GITHUB_URL}/pull/155`}>
            FCR EL #155&nbsp;<LinkArrow />
          </a>
          <a className="underline" href={`${GITHUB_URL}/pull/156`}>
            Real proof EL #156&nbsp;<LinkArrow />
          </a>
          <a className="underline" href="https://github.com/jiayaoqijia/lighthouse/pull/17">
            Durable CL FCR #17&nbsp;<LinkArrow />
          </a>
        </div>
      </div>
      <div className="mt-4 border-t border-(--line) pt-4 text-sm">
        <h4 className="font-bold text-eth-text">Earlier source-specific controls</h4>
        <ul className="my-2 flex flex-wrap gap-x-6 gap-y-2 font-mono text-eth-teal">
          {snapshot.historicalMilestones.map((milestone) => (
            <li key={milestone}>{milestone}</li>
          ))}
        </ul>
        <p className="text-eth-dim">These controls retain their original runtime records.</p>
      </div>
      <div className="mt-3 flex flex-wrap gap-4 text-sm text-eth-teal">
        <a
          className="underline"
          href={`${GITHUB_URL}/blob/${snapshot.reviewRevision}/${snapshot.stateRecord}`}
        >
          Reviewed state&nbsp;<LinkArrow />
        </a>
        <a className="underline" href={`${GITHUB_URL}/blob/${snapshot.revision}/${snapshot.latestRecord}`}>
          Bounded run record&nbsp;<LinkArrow />
        </a>
        <a className="underline" href={snapshot.companion.url}>
          Merged CL {snapshot.companion.revision.slice(0, 8)}&nbsp;<LinkArrow />
        </a>
        <a className="underline" href={`${GITHUB_URL}/blob/${snapshot.recordRevision}/${snapshot.record}`}>
          Earlier verification record&nbsp;<LinkArrow />
        </a>
        <a className="underline" href={`${GITHUB_URL}/blob/${snapshot.reviewRevision}/${snapshot.plan}`}>
          Next steps and source TODOs&nbsp;<LinkArrow />
        </a>
      </div>
    </aside>
  );
}
