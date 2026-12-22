import SectionHeading from '@/components/ui/SectionHeading';
import TerminalBlock from '@/components/ui/TerminalBlock';
import { DOCS_URL } from '@/lib/constants';
import { gettingStartedCommands } from '@/lib/data';
import styles from './GettingStarted.module.css';

export default function GettingStarted() {
  return (
    <section id="getting-started" className={styles.setup}>
      <header>
        <SectionHeading number="04" title="Get started" />
        <p>
          Build with <strong>Go 1.26.8+</strong>. To run a node, connect a compatible consensus client.
        </p>
      </header>
      <TerminalBlock commands={gettingStartedCommands} />
      <a href={DOCS_URL}>
        Setup documentation <span aria-hidden="true">↗</span>
      </a>
    </section>
  );
}
