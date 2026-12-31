import ClientRoadmap, { type StageReports } from '@/app/roadmap/ClientRoadmap';
import { pageMetadata } from '@/lib/metadata';

export const metadata = pageMetadata('cpp', '/roadmap/', 'Ethereum L1 Strawmap Implementation Roadmap',
  'Review evidence from the C++ execution and consensus clients alongside Ethereum upgrades.');

const reports: StageReports = {
  glamsterdam: ['Review block access lists, payload bids and builder requests across the two clients.', '/cpp/eips/#fork-glamsterdam'],
  hegota: ['The two clients replayed the fork at slot 640 on Hegotá devnet 1.', '/cpp/#hegota-pair'],
  i: ['The clients checked finalized Orb checkpoints under Izar rules.', '/cpp/#orb-pair'],
};

export default function CppRoadmap() {
  return <ClientRoadmap view="cpp" reports={reports} />;
}
