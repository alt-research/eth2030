import Link from 'next/link';
import LinkArrow from '@/components/ui/LinkArrow';
import { laterProofEntries, roadmapStatusNames } from '@/lib/roadmap';

export default function LaterProofWork() {
  return (
    <section id="later-proof-work" aria-label="Later proof proposals" className="report">
      <p className="mono text-eth-teal">Later rounds · no official fork assignment</p>
      <h3 className="mt-2 text-lg font-bold text-eth-text">
        Optional execution proofs and canonical guest research
      </h3>
      <p className="mt-2 text-sm leading-7 text-eth-dim">
        EIP-8025 remains a Draft outside the official Glamsterdam inclusion list. This later work is retained
        as unfinished research and does not reduce Glamsterdam progress.
      </p>
      <ul className="mt-3 grid gap-3 sm:grid-cols-2">
        {laterProofEntries.map((entry) => (
          <li
            key={entry.id}
            data-later-proof={entry.id}
            className="min-w-0 border border-(--line) p-3 text-sm leading-6"
          >
            <Link className="font-bold text-eth-teal underline" href={`/eips/${entry.id}/`}>
              {entry.number ? `EIP-${entry.number} · ` : ''}
              {entry.title}&nbsp;<LinkArrow />
            </Link>
            <p className="mt-1 text-eth-dim">
              {roadmapStatusNames[entry.status]} · project implementation label
            </p>
            <p className="mt-1 text-eth-dim">
              {entry.number === 8025
                ? 'Complete payload-bound proofs, proof-engine lifecycle, signed propagation and recovery under the adopted optional-proof contract.'
                : 'Execute actual Ethereum block transitions inside the proved guest, using authenticated state witnesses and independent root checks.'}
            </p>
          </li>
        ))}
      </ul>
    </section>
  );
}
