import RoadmapPage from '@/app/roadmap/RoadmapPage';
import { pageMetadata } from '@/lib/metadata';

export const metadata = pageMetadata(
  'go',
  '/roadmap/',
  'Ethereum L1 Strawmap Implementation Roadmap',
  'Track implementation progress, verification evidence and remaining work across the Ethereum L1 Strawmap.',
);

export default function Page() {
  return <RoadmapPage rattle={false} />;
}
