import { hegotaGroupE, hegotaQualification as q } from '@/lib/roadmap';
import { GITHUB_URL } from '@/lib/constants';

export default function HegotaProgress() {
  const positives = q.profiles.reduce((sum, lane) => sum + (lane.positive_cases ?? 0), 0);
  const negatives = q.profiles.reduce((sum, lane) => sum + (lane.negative_cases ?? 0), 0);
  const stats = [
    { value: `${q.profiles.length}/7`, label: 'Private devnet lanes passed' },
    { value: `${positives} / ${negatives}`, label: 'Positive / rejection controls' },
    { value: String(q.actualArtifactMutationsRejected), label: 'Artifact mutations rejected' },
    { value: `${q.checks.length}/23`, label: 'Qualified-head checks passed' },
  ];
  const evidenceLink = (path: string) => `${GITHUB_URL}/blob/${q.mergedRevision}/${path}`;
  return (
    <aside
      id="hegota-group-e"
      data-hegota-group-e="native-review"
      data-hegota-qualification="schema-2"
      aria-label="Hegotá A–E development qualification and protocol gates"
      className="report"
    >
      <p className="mono text-eth-teal">Hegotá · A–E · {q.reviewed}</p>
      <h3 className="mt-2 text-xl font-bold text-eth-text">
        Merged implementation. Verified private devnets.
      </h3>
      <p className="mt-3 text-base leading-7 text-eth-dim">
        <a className="text-eth-teal underline" href={`${GITHUB_URL}/pull/${q.mergedPr}`}>
          PR #{q.mergedPr}
        </a>{' '}
        is merged. All seven selected private profiles pass schema-2 admission: actual peer execution, fee and
        state readback, exact finalized payload bindings, historical restart data and owned cleanup.
        Public-network readiness is not claimed.
      </p>
      <dl className="metrics">
        {stats.map((stat) => (
          <div key={stat.label} className="min-w-0">
            <dt className="text-sm leading-6 text-eth-dim">{stat.label}</dt>
            <dd className="mt-1 text-2xl font-bold text-eth-teal">{stat.value}</dd>
          </div>
        ))}
      </dl>
      <p className="mt-4 text-sm leading-6 text-eth-dim">
        Qualification belongs to head{' '}
        <a className="text-eth-teal underline" href={`${GITHUB_URL}/commit/${q.qualifiedHead}`}>
          {q.qualifiedHead.slice(0, 8)}
        </a>
        , tested merge{' '}
        <a className="text-eth-teal underline" href={`${GITHUB_URL}/commit/${q.testedRevision}`}>
          {q.testedRevision.slice(0, 8)}
        </a>
        . Merged master{' '}
        <a className="text-eth-teal underline" href={`${GITHUB_URL}/commit/${q.mergedRevision}`}>
          {q.mergedRevision.slice(0, 8)}
        </a>{' '}
        has the same tree. Earlier schema-1 results retain their original scope.
      </p>
      <ul aria-label="Qualified private profiles" className="mt-4 flex flex-wrap gap-2">
        {q.profiles.map((lane) => (
          <li
            key={lane.id}
            data-hegota-profile={lane.id}
            className="border border-(--line) px-3 py-1 text-sm text-eth-teal"
          >
            {lane.id} · passed
          </li>
        ))}
      </ul>
      <ul aria-label="A–E implementation coverage" className="mt-6 grid gap-5 md:grid-cols-2">
        {q.groups.map((group) => (
          <li key={group.id} data-hegota-group={group.id}>
            <p className="text-sm text-eth-teal">
              Group {group.id} · {group.consumers} required native consumers
            </p>
            <h4 className="mt-1 text-base font-bold text-eth-text">{group.title}</h4>
            <p className="mt-2 text-sm leading-6 text-eth-dim">{group.detail}</p>
          </li>
        ))}
      </ul>
      <div className="mt-6 border border-(--line) p-4 text-sm leading-6 text-eth-dim">
        <p>
          <strong className="text-eth-text">Independent evidence:</strong> all seven network ZIP digests and
          raw artifacts were locally verified and re-admitted. History recovers {q.history.envelopes} original
          envelopes at slots {q.history.originalSlots.join(' / ')} through a CL joining at slot{' '}
          {q.history.observerJoinSlot}, with historical state retained after EL restart. Artifact mutation
          controls include mirrored peer and restart copies of wrong fees, state and nonces.
        </p>
        <p className="mt-3">
          Local native regression: {q.native.namedPasses.toLocaleString('en-US')} named passes;{' '}
          {q.native.optionalSkips} inventoried optional skips. All A–E required consumers pass full and race
          execution, with zero required race skips. Four actual-proof families pass {q.proofs.requiredCases}{' '}
          required producer/consumer cases with zero required skips.
        </p>
      </div>
      <details className="disclosure">
        <summary className="cursor-pointer text-base font-bold text-eth-text">
          Group E implementation detail
        </summary>
        <p className="mt-2 text-sm leading-6 text-eth-dim">
          Nine tasks, 36 reviewed criteria, 53 required native consumers. Local IL selection, explicit frozen
          research isolation and retained-view diagnostics are merged. Sponsor signing requires a capped
          uncompensated grant.
        </p>
        <ul className="mt-4 grid gap-5 md:grid-cols-2">
          {hegotaGroupE.rows.map((row) => (
            <li key={row.id} data-hegota-task={row.id}>
              <p className="text-sm text-eth-teal">
                {row.id} · {row.status}
              </p>
              <h5 className="mt-1 text-base font-bold text-eth-text">{row.title}</h5>
              <p className="mt-2 text-sm leading-6 text-eth-dim">{row.detail}</p>
            </li>
          ))}
        </ul>
      </details>
      <div data-hegota-release="blocked" className="mt-6 border border-eth-pink/30 p-4">
        <h4 className="text-base font-bold text-eth-pink">Public release gates remain open</h4>
        <ul className="mt-3 grid gap-4 md:grid-cols-2">
          {q.gates.map((gate) => (
            <li key={gate.id} data-hegota-gate={gate.id}>
              <h5 className="text-sm font-bold text-eth-text">{gate.title}</h5>
              <p className="mt-1 text-sm leading-6 text-eth-dim">{gate.detail}</p>
            </li>
          ))}
        </ul>
      </div>
      <div className="mt-5 flex flex-wrap gap-x-5 gap-y-3 text-sm text-eth-teal">
        <a className="underline" href={evidenceLink(q.auditRecord)}>
          A–E audit and boundaries
        </a>
        <a className="underline" href={evidenceLink(q.testingGuide)}>
          Reproduce the tests
        </a>
        <a className="underline" href={evidenceLink(q.localRecord)}>
          Native test evidence
        </a>
        <a className="underline" href={evidenceLink(q.sourceRecord)}>
          EIP source review
        </a>
        <a className="underline" href={`${GITHUB_URL}/actions/runs/${q.networkRun}`}>
          Seven-lane network run
        </a>
        <a className="underline" href={`${GITHUB_URL}/actions/runs/${q.proofRun}`}>
          Actual-proof run
        </a>
        <a className="underline" href={evidenceLink(hegotaGroupE.plan)}>
          Criterion register
        </a>
        <a className="underline" href={evidenceLink('docs/reviews/pr-172/LOCAL_POLICY_FIXES.md')}>
          Client-owned fixes and remaining gates
        </a>
        <a className="underline" href={evidenceLink('pkg/node/backend/engine_bogota.go')}>
          Reviewed native source
        </a>
      </div>
    </aside>
  );
}
