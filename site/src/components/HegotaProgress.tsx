import { hegotaGroupE, hegotaQualification as q } from '@/lib/roadmap';
import { GITHUB_URL } from '@/lib/constants';
import { devnetJob } from '@/lib/devnetProfiles';
import LinkArrow from './ui/LinkArrow';
import styles from './HegotaProgress.module.css';

const evidenceLink = (path: string) => `${GITHUB_URL}/blob/${q.mergedRevision}/${path}`;
const runLink = (run: number) => `${GITHUB_URL}/actions/runs/${run}`;

function Source({ href, children }: { href: string; children: string }) {
  return (
    <a className={styles.source} href={href}>
      {children}
      <LinkArrow />
    </a>
  );
}

function GroupETasks() {
  return (
    <div className={styles.tasks}>
      <h4>Group E implementation detail</h4>
      <p className={styles.taskStats}>
        <span>9 tasks</span>
        <span>36 reviewed criteria</span>
        <span>53 required native consumers</span>
      </p>
      <p>
        The merge covers local IL selection, isolation of frozen research and retained-view diagnostics.
        Sponsor signing requires a capped uncompensated grant.
      </p>
      {hegotaGroupE.rows.map((row) => (
        <details key={row.id} data-hegota-task={row.id}>
          <summary>
            <span>{row.id}</span>
            {row.title}
          </summary>
          <div className={styles.note}>
            <h5>{row.status}</h5>
            <p>{row.detail}</p>
          </div>
        </details>
      ))}
      <Source href={evidenceLink(hegotaGroupE.plan)}>Criterion register</Source>
    </div>
  );
}

function Coverage() {
  const largest = Math.max(...q.groups.map((group) => group.consumers));
  return (
    <div className={styles.coverage}>
      <header>
        <h3>Implementation</h3>
        <span>Required native consumers</span>
      </header>
      {q.groups.map((group) => (
        <details key={group.id} data-hegota-group={group.id} className={styles.group}>
          <summary>
            <b>{group.id}</b>
            <span>{group.title}</span>
            <i aria-hidden="true" style={{ width: `${(100 * group.consumers) / largest}%` }} />
            <strong>
              {group.consumers}
              <span className="sr-only"> required native consumers</span>
            </strong>
          </summary>
          <div className={styles.note}>
            <p>{group.detail}</p>
            {group.id === 'E' && <GroupETasks />}
          </div>
        </details>
      ))}
    </div>
  );
}

const gateIcons: Record<string, string> = {
  composition: 'M2 7 12 2l10 5-10 5z M2 12l10 5 10-5 M2 17l10 5 10-5',
  profile2: 'M4 2h10l6 6v14H4z M14 2v6h6 M8 12h8 M8 16h5',
  external: 'M9 2h6v6H9z M2 16h6v6H2z M16 16h6v6h-6z M12 8v4 M5 16v-4h14v4',
  proofs: 'M3 6 12 2l9 4v6c0 5-5 8-9 10-4-2-9-5-9-10z M8 12l3 3 5-6',
};

function ReleaseGates() {
  return (
    <section
      className={styles.gates}
      data-hegota-release="blocked"
      aria-label="Public release gates remain open"
    >
      <header>
        <h3>Release gates</h3>
        <span>{q.gates.length} open</span>
      </header>
      {q.gates.map((gate) => (
        <details key={gate.id} data-hegota-gate={gate.id}>
          <summary>
            <svg
              viewBox="0 0 24 24"
              width="24"
              height="24"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.7"
              aria-hidden="true"
            >
              <path d={gateIcons[gate.id]} />
            </svg>
            {gate.title}
          </summary>
          <p className={styles.note}>{gate.detail}</p>
        </details>
      ))}
    </section>
  );
}

function DevnetProfiles() {
  return (
    <div className={styles.network}>
      <header>
        <h3>Private devnets</h3>
        <Source href={runLink(q.networkRun)}>Network run</Source>
      </header>
      <ul aria-label="Qualified private profiles">
        {q.profiles.map((profile) => (
          <li key={profile.id} data-hegota-profile={profile.id}>
            <a href={devnetJob(q.checks, q.networkRun, profile.id) ?? runLink(q.networkRun)}>
              <svg viewBox="0 0 20 20" width="20" height="20" aria-hidden="true">
                <path
                  fill="currentColor"
                  fillRule="evenodd"
                  d="M0 0h20v20H0z M3 10l5 5 9-9-1.6-1.6L8 11.8 4.6 8.4z"
                />
              </svg>
              {profile.id}
              <span className="sr-only"> passed. View job</span>
            </a>
          </li>
        ))}
      </ul>
    </div>
  );
}

function Evidence() {
  const positives = q.profiles.reduce((sum, lane) => sum + (lane.positive_cases ?? 0), 0);
  const negatives = q.profiles.reduce((sum, lane) => sum + (lane.negative_cases ?? 0), 0);
  const stats = [
    { value: q.native.namedPasses.toLocaleString('en-US'), label: 'Named test passes' },
    { value: `${positives} / ${negatives}`, label: 'Positive / rejection controls' },
    { value: q.actualArtifactMutationsRejected, label: 'Artifact mutations rejected' },
    { value: q.proofs.requiredCases, label: 'Required proof cases' },
  ];
  const revisions = [
    ['Qualified head', q.qualifiedHead],
    ['Tested merge', q.testedRevision],
    ['Merged master', q.mergedRevision],
  ];
  return (
    <details className={styles.evidence} data-hegota-evidence="">
      <summary>
        <span>Test evidence</span>
        {stats.map((stat) => (
          <span key={stat.label}>
            <b>{stat.value}</b>
            {stat.label}
          </span>
        ))}
      </summary>
      <div className={styles.records}>
        <div>
          <h4>Private networks</h4>
          <p>
            {q.profiles.length}/7 profiles passed schema-2 checks for peer execution, fee and state readback,
            finalized payload bindings, restart data and cleanup.
          </p>
          <ol className={styles.history} aria-label="Historical recovery by slot">
            {q.history.originalSlots.map((slot) => (
              <li key={slot}>
                <b>Slot {slot}</b>Envelope
              </li>
            ))}
            <li>
              <b>Slot {q.history.observerJoinSlot}</b>CL joins
            </li>
          </ol>
          <p>
            The joining CL recovered {q.history.envelopes} envelopes. Historical state survived the EL
            restart.
          </p>
        </div>
        <div>
          <h4>Native tests and proofs</h4>
          <p>
            All required A–E consumers passed full and race runs without required skips. The suite recorded{' '}
            {q.native.optionalSkips} inventoried optional skips.
          </p>
          <p>
            Four proof families passed {q.proofs.requiredCases} required producer/consumer cases with zero
            required skips.
          </p>
          <div className={styles.links}>
            <Source href={evidenceLink(q.localRecord)}>Native test evidence</Source>
            <Source href={runLink(q.proofRun)}>Actual-proof run</Source>
          </div>
        </div>
        <div>
          <h4>Independent verification</h4>
          <p>Local verification covered all seven network ZIP digests and re-admitted the raw artifacts.</p>
          <p>
            Mutation controls tested incorrect fees, state and nonces in mirrored peer and restart copies.
          </p>
          <div className={styles.links}>
            <Source href={evidenceLink('docs/reviews/pr-172/LOCAL_POLICY_FIXES.md')}>
              Client fixes and remaining gates
            </Source>
          </div>
        </div>
      </div>
      <div className={styles.revisions}>
        <h4>Source revisions</h4>
        {revisions.map(([label, revision]) => (
          <a href={`${GITHUB_URL}/commit/${revision}`} key={revision}>
            {label}
            <code>{revision.slice(0, 8)}</code>
            <LinkArrow />
          </a>
        ))}
      </div>
      <div className={styles.scope}>
        <p>
          {q.checks.length}/23 checks passed on the qualified head. Merged master matches the tested merge
          tree. Earlier schema-1 results retain their original scope.
        </p>
        <Source href={evidenceLink(q.sourceRecord)}>EIP source review</Source>
        <Source href={evidenceLink('pkg/node/backend/engine_bogota.go')}>Reviewed native source</Source>
      </div>
    </details>
  );
}

export default function HegotaProgress() {
  return (
    <aside
      id="hegota-group-e"
      data-hegota-group-e="native-review"
      data-hegota-qualification="schema-2"
      aria-label="Historical Hegotá A–E prototype qualification and protocol gates"
      className={`report ${styles.report}`}
    >
      <div className={styles.review}>
        <a href={`${GITHUB_URL}/pull/${q.mergedPr}`}>
          <svg
            viewBox="0 0 24 24"
            width="21"
            height="21"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            aria-hidden="true"
          >
            <path d="M6 8v8m0-8c0 7 9 2 11 8" />
            <circle cx="6" cy="5" r="3" />
            <circle cx="6" cy="19" r="3" />
            <circle cx="18" cy="19" r="3" />
          </svg>
          Merged PR #{q.mergedPr}
          <LinkArrow />
        </a>
        <span>{q.reviewed}</span>
        <Source href={evidenceLink(q.auditRecord)}>A–E audit</Source>
        <Source href={evidenceLink(q.testingGuide)}>Reproduce the tests</Source>
      </div>
      <p className="my-4 text-sm text-eth-dim">
        These historical prototype results cover Frame and FOCIL profiles at {q.testedRevision.slice(0, 8)}.
        Core developers declined FOCIL for Hegotá on 10 December 2026. The tests predate the 21 December Frame draft.
      </p>
      <div className={styles.overview}>
        <Coverage />
        <ReleaseGates />
      </div>
      <DevnetProfiles />
      <Evidence />
    </aside>
  );
}
