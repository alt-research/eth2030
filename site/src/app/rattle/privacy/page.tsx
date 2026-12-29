import PrivacyPage from '@/app/privacy/PrivacyPage';
import { pageMetadata } from '@/lib/metadata';

export const metadata = pageMetadata(
  'rattle',
  '/privacy/',
  'Privacy Policy',
  'Privacy Policy for the ETH2030 website.',
);

export default function Page() {
  return <PrivacyPage />;
}
