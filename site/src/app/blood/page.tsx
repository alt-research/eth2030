import ClientOverview from '@/components/ClientOverview';
import { bloodEvidence, bloodReview } from '@/data/bloodEvidence';
import { bloodWarning } from '@/data/projects';
import { overviewMetadata } from '@/lib/metadata';

export const metadata = overviewMetadata('blood');

export default function Blood() {
  return (
    <ClientOverview
      view="blood" review={bloodReview} warning={bloodWarning}
      intro="Each report covers one Blood client. The network runs below used different client pairings."
      reports={bloodEvidence.map(r => ({
        ...r,
        kind: r.kind === 'Tested' ? 'Test suite' : r.visibility + ' network',
        title: r.kind === 'Tested' ? r.property : r.network,
        context: r.kind === 'Tested' ? r.version : r.date ?? r.property,
      }))}
    />
  );
}
