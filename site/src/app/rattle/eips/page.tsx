import EipsPage from '@/app/eips/EipsPage';
import { pageMetadata } from '@/lib/metadata';

export const metadata = pageMetadata(
  'rattle',
  '/eips/',
  'Ethereum Improvement Proposal Tracker',
  'Find Ethereum proposals and roadmap features with Rattle source references, tests and proofs.',
);

export default function Page() {
  return <EipsPage rattle />;
}
