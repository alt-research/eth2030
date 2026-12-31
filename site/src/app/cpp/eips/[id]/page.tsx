import ClientEntryPage, { clientMetadata, clientParams } from '@/app/eips/[id]/ClientEntryPage';
import type { EntryParams } from '@/app/eips/[id]/EntryPage';
import { cppReview } from '@/data/cppEvidence';

export function generateStaticParams() {
  return clientParams('cpp');
}

export function generateMetadata(props: EntryParams) {
  return clientMetadata('cpp', props);
}

export default function Page(props: EntryParams) {
  return <ClientEntryPage {...props} view="cpp" review={cppReview} />;
}
