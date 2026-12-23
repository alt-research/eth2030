import type { Diagram, ExampleKind, Mechanism } from '@/lib/mechanisms';
import { StaticDiagram } from './Diagram';
import { Auction, Blobs, Fees, Frames, Inclusion, Schedule } from './Examples';
import styles from './overview.module.css';

const examples = {
  fees: Fees,
  schedule: Schedule,
  auction: Auction,
  inclusion: Inclusion,
  frames: Frames,
  blobs: Blobs,
} satisfies Record<ExampleKind, React.ComponentType>;

function Illustration({ diagram }: { diagram: Diagram }) {
  if (diagram.length === 1) {
    const Example = examples[diagram[0]];
    return <Example />;
  }
  return <StaticDiagram diagram={diagram} />;
}

export default function Overview({ model }: { model: Mechanism }) {
  return (
    <section className={styles.overview} aria-labelledby="overview">
      <div className={styles.intro}>
        <h2 className="display" id="overview">
          Overview
        </h2>
        <p>{model.note}</p>
      </div>
      <Illustration diagram={model.diagram} />
    </section>
  );
}
