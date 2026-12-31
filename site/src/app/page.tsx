import { overviewMetadata } from '@/lib/metadata';
import Hero from '@/components/Hero';
import FeaturesGrid from '@/components/FeaturesGrid';
import RoadmapTimeline from '@/components/RoadmapTimeline';
import OpenWork from '@/components/OpenWork';
import GettingStarted from '@/components/GettingStarted';
import { GITHUB_URL, SITE_URL } from '@/lib/constants';
import { roadmapProgress, roadmapStages } from '@/lib/roadmap';
import { openWorkByUpgrade } from '@/lib/filterEntries';

const upgrades = roadmapStages.map((stage) => ({ stage, ...roadmapProgress(stage.id) }));
const openWork = openWorkByUpgrade(upgrades);

export const metadata = overviewMetadata('go');

const structuredData = {
  '@context': 'https://schema.org',
  '@graph': [
    {
      '@type': 'WebSite',
      '@id': `${SITE_URL}#website`,
      name: 'ETH2030',
      url: SITE_URL,
      inLanguage: 'en',
      about: { '@id': `${SITE_URL}#project` },
    },
    {
      '@type': 'SoftwareSourceCode',
      '@id': `${SITE_URL}#project`,
      name: 'ETH2030 Go',
      url: SITE_URL,
      description: 'Experimental Ethereum execution client in Go exploring the Ethereum L1 Strawmap.',
      codeRepository: GITHUB_URL,
      programmingLanguage: 'Go',
    },
  ],
};

export default function Home() {
  return (
    <main className="wrap home">
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: JSON.stringify(structuredData).replace(/</g, '\\u003c') }}
      />
      <Hero />
      <aside className="meet-rattle">
        Exploring consensus clients or virtual machines?{' '}
        <a className="underline" href="/rattle/">Meet the four ETH2030 Rattle projects.</a>{' '}
        <a className="underline" href="/blood/">Explore both ETH2030 Blood clients.</a>{' '}
        <a className="underline" href="/cpp/">See the ETH2030 C++ clients in action.</a>
      </aside>
      <RoadmapTimeline upgrades={upgrades} />
      <OpenWork {...openWork} />
      <FeaturesGrid />
      <GettingStarted />
    </main>
  );
}
