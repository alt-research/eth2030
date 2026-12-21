import type { Metadata } from 'next';
import EipTracker from './EipTracker';

export const metadata: Metadata = {
  title: 'Ethereum Improvement Proposal Tracker — ETH2030',
  description: 'Browse Ethereum Improvement Proposals and Strawmap features tracked by ETH2030, with implementation status, source code and test evidence.',
  alternates: { canonical: '/eips/' },
};

export default function EipsPage() {
  return <EipTracker />;
}
