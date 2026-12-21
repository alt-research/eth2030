import SectionHeading from '@/components/ui/SectionHeading';
import TerminalBlock from '@/components/ui/TerminalBlock';
import { gettingStartedCommands } from '@/lib/data';

export default function GettingStarted() {
  return (
    <section id="getting-started" className="getting-started">
      <SectionHeading
        title="Getting Started"
        subtitle="Build and explore the code"
      />

      <div className="setup">
        <TerminalBlock commands={gettingStartedCommands} />

        <div className="mt-6 text-sm text-eth-dim">
          Requires Go 1.26.8+. Running an Ethereum node also requires a compatible consensus client; see the project documentation for configuration and current limitations.
        </div>
      </div>
    </section>
  );
}
