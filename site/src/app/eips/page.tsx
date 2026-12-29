import EipsPage from '@/app/eips/EipsPage';
import { pageMetadata } from '@/lib/metadata';

export const metadata = pageMetadata(
  'go',
  '/eips/',
  'Ethereum Improvement Proposal Tracker',
  'Browse Ethereum Improvement Proposals and Strawmap features tracked by ETH2030, with implementation status, source code and test evidence.',
);

export default function Page() {
  return <EipsPage rattle={false} />;
}
