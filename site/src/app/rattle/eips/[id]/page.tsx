import EntryPage, { entryMetadata, type EntryParams } from '@/app/eips/[id]/EntryPage';
export { generateStaticParams } from '@/app/eips/[id]/EntryPage';

export function generateMetadata(props: EntryParams) {
  return entryMetadata(props, 'rattle');
}

export default function Page({ params }: EntryParams) {
  return <EntryPage params={params} rattle />;
}
