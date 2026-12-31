import EipsPage from '@/app/eips/EipsPage';
import { pageMetadata } from '@/lib/metadata';

export const metadata = pageMetadata(
  'cpp',
  '/eips/',
  'Ethereum Improvement Proposal Tracker',
  'Review execution and consensus source paths for EIPs in the two C++ clients.',
);

export default function Page() {
  return <EipsPage view="cpp" />;
}
