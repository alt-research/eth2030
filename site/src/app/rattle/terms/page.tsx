import TermsPage from '@/app/terms/TermsPage';
import { pageMetadata } from '@/lib/metadata';

export const metadata = pageMetadata(
  'rattle',
  '/terms/',
  'Terms of Service',
  'Terms of Service for the ETH2030 website and open-source software.',
);

export default function Page() {
  return <TermsPage view="rattle" />;
}
