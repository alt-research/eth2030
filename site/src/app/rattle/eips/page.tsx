import EipsPage from '@/app/eips/EipsPage';
import { pageMetadata } from '@/lib/metadata';

export const metadata = pageMetadata(
  'rattle',
  '/eips/',
  'Ethereum Improvement Proposal Tracker',
  'Browse Ethereum proposals implemented in the Rattle repositories, with source files, tests and scoped proofs.',
);

export default function Page() {
  return <EipsPage view="rattle" />;
}
