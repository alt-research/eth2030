import ClientEntryPage, { clientMetadata, clientParams } from '@/app/eips/[id]/ClientEntryPage';
import type { EntryParams } from '@/app/eips/[id]/EntryPage';
import { bloodReview } from '@/data/bloodEvidence';

export function generateStaticParams() {
  return clientParams('blood');
}

export function generateMetadata(props: EntryParams) {
  return clientMetadata('blood', props);
}

export default function Page(props: EntryParams) {
  return <ClientEntryPage {...props} view="blood" review={bloodReview} />;
}
