import { reportsFor, unknown } from '@/lib/evidence';
import { owner, viewLabel, type Implementation } from '@/data/projects';
import { STRAWMAP_REVISION } from '@/data/eips';
import LinkArrow from '@/components/ui/LinkArrow';
import { GITHUB_URL, STRAWMAP_URL } from '@/lib/constants';
import { directions, evidencePath, revision } from './evidence';
import { DirectionArt, SignalArt } from './Artwork';
import styles from './notes.module.css';

const findings = {
  registration: (
    <>
      The validator key registry uses a <strong>stub rather than a real signature check</strong>. Its unit
      tests do not establish security.
    </>
  ),
  signatures: (
    <>
      The hash signature and PQ attestation experiments <strong>do not establish conformance</strong> to
      leanSPHINCS or leanXMSS.
    </>
  ),
  proofs: (
    <>
      The code still needs comparison with leanVM and leanDA, plus{' '}
      <strong>independent security and interoperability tests</strong>.
    </>
  ),
};

const sources = [
  { type: 'EF Strawmap', title: 'Architecture and current drawing', href: STRAWMAP_URL },
  {
    type: 'EF Protocol',
    title: 'Current and Emerging Priorities',
    href: 'https://blog.ethereum.org/2026/09/07/protocol-priorities',
    date: 'Sep 2026',
  },
  { type: 'EIP-8141', title: 'Frame transactions', href: 'https://eips.ethereum.org/EIPS/eip-8141' },
];

function ResearchHeader({ view }: { view: Implementation }) {
  return (
    <header>
      <div className={styles.banner}>
        <div>
          <p className="mono">
            Research notes
            {view === 'cpp' ? (
              <time dateTime="2026-12-31">Dec 31, 2026</time>
            ) : view === 'blood' ? (
              <time dateTime="2026-12-30">Dec 30, 2026</time>
            ) : view === 'rattle' ? (
              <time dateTime="2026-12-28">Dec 28, 2026</time>
            ) : (
              <time dateTime="2026-11-12">Nov 12, 2026</time>
            )}
          </p>
          <h1 className="display">
            Post-quantum <span>Ethereum</span>
          </h1>
        </div>
        <SignalArt />
      </div>
      <details className={styles.scope}>
        <summary>
          <strong>
            <svg viewBox="0 0 20 20" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.8">
              <path d="M10 2 19 18H1ZM10 7V12M10 13.5V15.5" />
            </svg>
            Experimental code
          </strong>
          <span>No claim of quantum resistance, audited cryptography or production readiness.</span>
          <b>Research scope</b>
        </summary>
        <dl>
          <div>
            <dt>
              EF Strawmap <time dateTime="2026-12-14">{STRAWMAP_REVISION}</time>
            </dt>
            <dd>
              The draft places the hash-based L1 milestone (PQAI L1) at Izar. These notes make no claim of
              compatibility, security review or integration with a production consensus client.
            </dd>
          </div>
          <div>
            <dt>
              Protocol priorities <time dateTime="2026-09">Sep 2026</time>
            </dt>
            <dd>
              The Ethereum Foundation’s September post describes minimum viable post-quantum security at that
              time. Check the{' '}
              <a href={STRAWMAP_URL} className="underline" target="_blank" rel="noreferrer">
                current Strawmap
              </a>{' '}
              for milestone placement.
            </dd>
          </div>
        </dl>
      </details>
    </header>
  );
}

function CppDirection({ id }: { id: (typeof directions)[number]['id'] }) {
  if (id === 'proofs') return <p>{unknown}</p>;
  if (id === 'registration') return (
    <>
      <p>On Hegotá devnet 1, eth-cpp reads registration requests and eth-cl-cpp updates validator and builder records. The draft now uses different contract addresses.</p>
      <div className={styles.links}>
        <a href="/cpp/eips/eip-8483/">EIP-8483 registration code <LinkArrow direction="right" /></a>
        <a href="/cpp/#hegota-pair">Paired fork replay <LinkArrow direction="right" /></a>
      </div>
    </>
  );
  return (
    <>
      <p>Under Izar rules, eth-cl-cpp checks XMSS signatures for individual attesters and selects a rotating sample of validators outside the core. Its test attester relies on the Orb beacon service.</p>
      <div className={styles.links}>
        <a href="/cpp/eips/eip-8530/">EIP-8530 signatures <LinkArrow direction="right" /></a>
        <a href="/cpp/eips/eip-8558/">EIP-8558 sampling <LinkArrow direction="right" /></a>
        <a href="/cpp/#orb-pair">Orb checkpoint replay <LinkArrow direction="right" /></a>
      </div>
    </>
  );
}

function BloodDirection({ id }: { id: (typeof directions)[number]['id'] }) {
  if (id === 'proofs') return <p>{unknown}</p>;
  const registration = id === 'registration';
  return (
    <>
      <p>
        {registration
          ? 'eth-cl-blood processes validator and builder key registrations in Heze. This review covers consensus processing only.'
          : 'The team exercised validator restarts on a private Izar network. On the public devnet, the beacon node followed the chain without validators.'}
      </p>
      <div className={styles.links}>
        <a href={registration ? '/blood/eips/eip-8483/' : '/blood/eips/eip-8558/'}>
          {registration ? 'EIP-8483 registration code' : 'EIP-8558 voting code'} <LinkArrow direction="right" />
        </a>
        {!registration && <>
          <a href="/blood/#private-izar">Private validator rehearsal <LinkArrow direction="right" /></a>
          <a href="/blood/#consensus-orbit">Public orb-devnet-1 run <LinkArrow direction="right" /></a>
        </>}
      </div>
    </>
  );
}

function ResearchDirections({ view }: { view: Implementation }) {
  return (
    <section aria-labelledby="directions">
      <header className={styles.heading}>
        <h2 className="display" id="directions">
          Research directions
        </h2>
        {view !== 'go' ? (
          <a href={`/${view}/#evidence`}>
            {viewLabel[view]} reports <LinkArrow direction="right" />
          </a>
        ) : (
          <a href={`${GITHUB_URL}/commit/${revision}`} target="_blank" rel="noreferrer">
            Go code snapshot <code>{revision.slice(0, 8)}</code>
            <LinkArrow className={styles.arrow} />
          </a>
        )}
      </header>
      <div className={styles.directions}>
        {directions.map(({ id, title, evidence }) => (
          <article key={id} id={id} aria-labelledby={id + '-title'}>
            <DirectionArt direction={id} />
            <h3 id={id + '-title'}>{title}</h3>
            {view === 'cpp' ? (
              <CppDirection id={id} />
            ) : view === 'blood' ? (
              <BloodDirection id={id} />
            ) : view === 'rattle' ? (
              <>
                <p>
                  {id === 'registration'
                    ? 'The private Izar rehearsal tested registration with small keys and one consensus implementation.'
                    : id === 'signatures'
                      ? 'A simulated validator key change and the leanVM port vectors check different parts of signing.'
                      : 'The port tests compare results. Its proof covers memory safety. Upstream adoption remains a proposal.'}
                </p>
                <div className={styles.links}>
                  {reportsFor(id).map((r) => (
                    <a href={'/rattle/#' + r.id} key={r.id}>
                      <span>
                        {r.property}
                        <small className="block">
                          {owner(r.project).repoName} ({r.kind})
                        </small>
                        <small className="block">{r.version}</small>
                      </span>
                      <LinkArrow className={styles.arrow} direction="right" />
                    </a>
                  ))}
                </div>
              </>
            ) : (
              <>
                <p>{findings[id]}</p>
                <div className={styles.links}>
                  {evidence.map(([label, kind, path]) => (
                    <a
                      key={path}
                      href={`${GITHUB_URL}/${evidencePath(kind, path)}`}
                      target="_blank"
                      rel="noreferrer"
                    >
                      <svg
                        className={styles.file}
                        viewBox="0 0 20 20"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="1.7"
                        aria-hidden="true"
                      >
                        {kind === 'tree' ? (
                          <path d="M1.5 16.5V3.5H8L11 6H18.5V16.5ZM2 8.5H18" />
                        ) : (
                          <path d="M3 1.5H12L17 6.5V18.5H3ZM11.5 2V7H17M6.5 10.5H13.5M6.5 14H11" />
                        )}
                      </svg>
                      {label}
                      <LinkArrow className={styles.arrow} />
                    </a>
                  ))}
                </div>
              </>
            )}
          </article>
        ))}
      </div>
    </section>
  );
}

function References() {
  return (
    <section className={styles.references} aria-labelledby="sources">
      <div>
        <h2 className="display" id="sources">
          Primary sources
        </h2>
        <ul>
          {sources.map(({ type, title, href, date }) => (
            <li key={href}>
              <a href={href} target="_blank" rel="noreferrer">
                <span>{type}</span> <strong>{title}</strong>
                {date && <time dateTime="2026-09">{date}</time>}
                <LinkArrow className={styles.arrow} />
              </a>
            </li>
          ))}
        </ul>
      </div>
      <a href="https://pqtracker.xyz/" className={styles.tracker} target="_blank" rel="noreferrer">
        <strong className="display">PQ Tracker</strong>
        <LinkArrow className={styles.arrow} />
        <p>Compare post-quantum work across Ethereum and other chains.</p>
      </a>
    </section>
  );
}

export default function PQRoadmapPage({ view }: { view: Implementation }) {
  return (
    <main className={`wrap ${styles.page}`}>
      <ResearchHeader view={view} />
      <ResearchDirections view={view} />
      <References />
    </main>
  );
}
