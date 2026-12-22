import type { Metadata } from 'next';
import Link from 'next/link';
import { GITHUB_URL } from '@/lib/constants';

export const metadata: Metadata = {
  title: 'Post-Quantum Ethereum Research Notes — ETH2030',
  description:
    'Read ETH2030 research notes on post-quantum Ethereum, with source code, tests and the scope of each experiment.',
  alternates: { canonical: '/pq-roadmap/' },
};

const repo = GITHUB_URL;
const revision = '81951e52373bebb01405c9cefadc39ff3b6304d3';
const base = `${repo}/blob/${revision}`;
const tree = `${repo}/tree/${revision}`;

export default function PQRoadmapPage() {
  return (
    <main className="wrap notes">
      <header>
        <div className="mono">
          <Link href="/">← Back to ETH2030</Link>
          <span>Research notes</span>
          <time dateTime="2026-11-12">November 12, 2026</time>
        </div>
        <h1 className="display">Post-quantum Ethereum</h1>
        <div className="notes-intro">
          <p>
            The EF Strawmap explores a hash-based post-quantum L1 across consensus, data availability and
            execution. ETH2030 contains related experimental code; the mapping below does not establish
            compatibility with the evolving designs.
          </p>
          <div className="notice">
            The November 2 Strawmap is a draft. The EF&apos;s September description of minimum viable
            post-quantum security is historical context; consult the current map for milestone placement. No
            claim of quantum resistance, audited cryptography or production readiness is made here.
          </div>
        </div>
      </header>
      <h2 className="display">Directions and evidence</h2>
      <div className="copy">
        <article>
          <h3>PQ key registration</h3>
          <p>
            A validator key registry and unit tests exist. Its registration verification explicitly uses a
            stub rather than a real signature check; it is not a secure registration implementation.
          </p>
          <div className="sources">
            <a href={`${base}/pkg/crypto/pqc/pubkey_registry.go`}>Source</a>
            <a href={`${base}/pkg/crypto/pqc/pubkey_registry_test.go`}>Tests</a>
          </div>
        </article>
        <article>
          <h3>Signatures and attestations</h3>
          <p>
            The repository contains hash-signature and PQ attestation experiments. Their presence does not
            establish conformance to leanSPHINCS or leanXMSS, security review, or integration with a
            production consensus client.
          </p>
          <div className="sources">
            <a href={`${tree}/pkg/crypto/pqc`}>Cryptography code</a>
            <a href={`${tree}/pkg/consensus/pq`}>Attestation code and tests</a>
          </div>
        </article>
        <article>
          <h3>Proofs and data availability</h3>
          <p>
            Proof and data-availability experiments need a separate comparison with leanVM and leanDA
            specifications and independent interoperability and security testing. No equivalence is
            asserted.
          </p>
          <div className="sources">
            <a href={`${tree}/pkg/proofs`}>Proof code</a>
            <a href={`${tree}/pkg/das`}>Data availability code</a>
          </div>
        </article>
      </div>
      <h2 className="display">Primary sources</h2>
      <ul className="copy">
        <li>
          <a href="https://strawmap.org/">EF Architecture Strawmap and current drawing</a>
        </li>
        <li>
          <a href="https://blog.ethereum.org/2026/09/07/protocol-priorities">
            EF Protocol: Current and Emerging Priorities, September 2026
          </a>
        </li>
        <li>
          <a href="https://eips.ethereum.org/EIPS/eip-8141">EIP-8141: Frame Transaction</a>
        </li>
      </ul>
      <p className="copy mt-8">
        For where Ethereum and other chains stand on post-quantum work, see the{' '}
        <a href="https://pqtracker.xyz/">PQ Tracker</a>.
      </p>
    </main>
  );
}
