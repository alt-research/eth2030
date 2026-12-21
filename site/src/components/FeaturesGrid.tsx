import SectionHeading from '@/components/ui/SectionHeading';
import { evidence, developmentSnapshot } from '@/lib/data';
import { GITHUB_URL } from '@/lib/constants';

const revision = developmentSnapshot.revision;
const base = GITHUB_URL;

export default function FeaturesGrid() {
  return (
    <section id="features" className="research">
      <SectionHeading
        title="Research you can inspect"
        subtitle="Selected code and tests, with the limits of this review"
      />
      <div className="copy">
        <p className="text-eth-text/80 text-sm leading-7 mb-8">
          ETH2030 is an experimental execution client and research codebase. Sources use the stated review
          revision where shown; other links are pinned to merged revision{' '}
          <a className="text-eth-teal underline" href={`${base}/commit/${revision}`}>
            {revision.slice(0, 7)}
          </a>
          . The {developmentSnapshot.date} update records the merged Glamsterdam development target and its
          final source-specific qualification. Later-fork work and production acceptance remain tracked
          separately.
        </p>
        <div className="studies">
          {evidence.map((item) => (
            <article key={item.eip}>
              <header>
                <p className="mono">{item.qualification}</p>
                <h3>{item.title}</h3>
              </header>
              <div>
                <p className="text-sm text-eth-text/80 leading-6">{item.summary}</p>
                <p className="text-sm text-eth-dim leading-6 mt-3">{item.limit}</p>
                {item.revision && (
                  <p className="mt-3 text-xs text-eth-dim">
                    Review source {item.revision.slice(0, 8)} · source-specific evidence
                  </p>
                )}
              </div>
              <div className="sources">
                <a
                  className="text-eth-purple underline"
                  href={`https://eips.ethereum.org/EIPS/eip-${item.eip}`}
                >
                  {item.spec}
                </a>
                <a
                  className="text-eth-teal underline"
                  href={`${base}/${item.code.endsWith('.go') ? 'blob' : 'tree'}/${item.revision ?? revision}/${item.code}`}
                >
                  Source
                </a>
                <a
                  className="text-eth-teal underline"
                  href={`${base}/blob/${item.revision ?? revision}/${item.test}`}
                >
                  Tests
                </a>
              </div>
            </article>
          ))}
        </div>
        <p className="mt-8 text-sm text-eth-text/80 leading-7">
          Independent Geth full/snap late join, authenticated moving-pivot recovery, original-datadir restart
          and historical state/BAL readback have retained qualification evidence. Longer-duration operation,
          storage growth and production-scale interoperability remain open. The opt-in 3SF/PQ observer does
          not replace the external consensus client.{' '}
          <a className="text-eth-teal underline" href={`${base}/blob/${revision}/docs/track3-node.md`}>
            Node sync details
          </a>{' '}
          ·{' '}
          <a
            className="text-eth-teal underline"
            href={`${base}/blob/${revision}/docs/track3-remaining-acceptance.md`}
          >
            Remaining acceptance tests
          </a>
        </p>
        <p className="mt-8 text-sm text-eth-dim leading-7">
          Unit tests exercise specific code paths; they do not establish protocol conformance, security or
          cross-client interoperability. The roadmap is broader than the areas reviewed here.
        </p>
      </div>
    </section>
  );
}
