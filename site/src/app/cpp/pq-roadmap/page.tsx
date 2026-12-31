import PQRoadmapPage from '@/app/pq-roadmap/PQRoadmapPage';
import { pageMetadata } from '@/lib/metadata';

export const metadata = pageMetadata(
  'cpp',
  '/pq-roadmap/',
  'Post-Quantum Ethereum Research Notes',
  'Review C++ registration requests on Hegotá devnet 1 and XMSS attestations and validator sampling under Izar rules.',
);

export default function Page() {
  return <PQRoadmapPage view="cpp" />;
}
