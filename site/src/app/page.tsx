import Hero from '@/components/Hero';
import FeaturesGrid from '@/components/FeaturesGrid';
import RoadmapTimeline from '@/components/RoadmapTimeline';
import GettingStarted from '@/components/GettingStarted';

export default function Home() {
  return (
    <main className="min-h-screen">
      <Hero />
      <FeaturesGrid />
      <RoadmapTimeline />
      <GettingStarted />
    </main>
  );
}
