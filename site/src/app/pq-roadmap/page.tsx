import PQRoadmapPage from '@/app/pq-roadmap/PQRoadmapPage';
import { pageMetadata } from '@/lib/metadata';

export const metadata = pageMetadata(
  'go',
  '/pq-roadmap/',
  'Post-Quantum Ethereum Research Notes',
  'Read ETH2030 research notes on post-quantum Ethereum, with source code, tests and the scope of each experiment.',
);

export default function Page() {
  return <PQRoadmapPage rattle={false} />;
}
