import EipsPage from '@/app/eips/EipsPage';
import { pageMetadata } from '@/lib/metadata';

export const metadata = pageMetadata(
  'blood',
  '/eips/',
  'Ethereum Improvement Proposal Tracker',
  'Review execution and consensus source paths for EIPs in the two Blood clients.',
);

export default function Page() {
  return <EipsPage view="blood" />;
}
