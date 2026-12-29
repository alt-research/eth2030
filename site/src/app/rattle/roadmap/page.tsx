import RoadmapPage from '@/app/roadmap/RoadmapPage';
import { pageMetadata } from '@/lib/metadata';

export const metadata = pageMetadata(
  'rattle',
  '/roadmap/',
  'Ethereum L1 Strawmap Implementation Roadmap',
  'Explore Ethereum upgrades with test results and project reports from the Rattle clients and virtual machines.',
);

export default function Page() {
  return <RoadmapPage rattle />;
}
