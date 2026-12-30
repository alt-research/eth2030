import PQRoadmapPage from '@/app/pq-roadmap/PQRoadmapPage';
import { pageMetadata } from '@/lib/metadata';

export const metadata = pageMetadata(
  'blood',
  '/pq-roadmap/',
  'Post-Quantum Ethereum Research Notes',
  'Review eth-cl-blood key registration and validator experiments under draft Izar rules.',
);

export default function Page() {
  return <PQRoadmapPage view="blood" />;
}
