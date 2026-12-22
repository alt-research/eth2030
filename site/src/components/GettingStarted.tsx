import SectionHeading from '@/components/ui/SectionHeading';
import TerminalBlock from '@/components/ui/TerminalBlock';
import { DOCS_URL } from '@/lib/constants';
import { gettingStartedCommands } from '@/lib/data';

export default function GettingStarted() {
  return (
    <section id="getting-started" className="setup">
      <header className="stripes">
        <SectionHeading number="03" title="Get started" />
        <p>
          Build with <strong>Go 1.26.8+</strong>. To run a node, connect a compatible consensus client.
        </p>
        <a href={DOCS_URL}>
          Setup documentation <span aria-hidden="true">↗</span>
        </a>
      </header>
      <TerminalBlock commands={gettingStartedCommands} />
    </section>
  );
}
