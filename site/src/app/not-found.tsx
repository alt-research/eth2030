import Link from 'next/link';
import PageHeading from '@/components/ui/PageHeading';

export default function NotFound() {
  return (
    <main className="wrap">
      <PageHeading title="404" label="ETH2030">
        <p>This page could not be found.</p>
        <Link href="/">← Back to ETH2030</Link>
      </PageHeading>
    </main>
  );
}
