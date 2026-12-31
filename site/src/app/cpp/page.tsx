import ClientOverview from '@/components/ClientOverview';
import { cppEvidence, cppReview } from '@/data/cppEvidence';
import { cppWarning } from '@/data/projects';
import { overviewMetadata } from '@/lib/metadata';

export const metadata = overviewMetadata('cpp');

export default function Cpp() {
  return (
    <ClientOverview
      view="cpp" review={cppReview} warning={cppWarning} reports={cppEvidence}
      intro="The first two runs paired the C++ clients on public devnets. Each report names the clients involved and the limits of the comparison."
    />
  );
}
