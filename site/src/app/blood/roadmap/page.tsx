import ClientRoadmap, { type StageReports } from '@/app/roadmap/ClientRoadmap';
import { pageMetadata } from '@/lib/metadata';

export const metadata = pageMetadata('blood', '/roadmap/', 'Ethereum L1 Strawmap Implementation Roadmap',
  'Review evidence from the Blood execution and consensus clients alongside Ethereum upgrades.');

const reports: StageReports = {
  glamsterdam: ['eth-blood tested Amsterdam execution rules. See the consensus changes by EIP.', '/blood/#amsterdam-tests'],
  hegota: ['eth-cl-blood handles key registration requests and reads frame transaction blob references.', '/blood/eips/eip-8483/#blood-evidence'],
  i: ['eth-cl-blood ran a private validator rehearsal and followed the public orb-devnet-1 chain.', '/blood/pq-roadmap/#signatures'],
};

export default function BloodRoadmap() {
  return <ClientRoadmap view="blood" reports={reports} />;
}
