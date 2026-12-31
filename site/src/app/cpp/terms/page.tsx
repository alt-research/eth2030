import TermsPage from '@/app/terms/TermsPage';
import { pageMetadata } from '@/lib/metadata';

export const metadata = pageMetadata(
  'cpp',
  '/terms/',
  'Terms of Service',
  'Terms of Service for the ETH2030 website and experimental C++ clients.',
);

export default function Page() {
  return <TermsPage view="cpp" />;
}
