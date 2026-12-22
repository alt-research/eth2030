import LinkArrow from '@/components/ui/LinkArrow';
import TerminalBlock from '@/components/ui/TerminalBlock';
import { DOCS_URL } from '@/lib/constants';
import { gettingStartedCommands } from '@/lib/data';
import styles from './GettingStarted.module.css';

export default function GettingStarted() {
  return (
    <section id="getting-started" className={styles.setup}>
      <header>
        <h2 className="display">Get started</h2>
        <p>
          Build with <strong>Go 1.26.8+</strong>. To run a node, connect a compatible consensus client.
        </p>
      </header>
      <TerminalBlock commands={gettingStartedCommands} />
      <a href={DOCS_URL}>
        Setup documentation <LinkArrow />
      </a>
    </section>
  );
}
