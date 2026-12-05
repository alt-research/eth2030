import Link from 'next/link';
import { chainsData, rankedChains, type Chain } from '@/lib/pqai-chains';
import { SectionHead } from './parts';
import { cx } from './cx';

const STEPS = chainsData.stages.length;
const WORDS = ['No', 'One', 'Two', 'Three', 'Four', 'Five', 'Six', 'Seven', 'Eight', 'Nine', 'Ten'];
const count = (n: number) => WORDS[n] ?? String(n);

/** Six cells lit up to a stage, the same mark as the hero rows. */
export function StageCells({ stage }: { stage: number }) {
  return <span className={cx('hm-bar')} aria-hidden="true">
    {Array.from({ length: STEPS }, (_, i) => <i key={i} className={cx(i < stage ? 'on' : '')} />)}
  </span>;
}

const where = (side: string, s: Chain['accounts']) => `${side}: ${s.stage === null ? 'not applicable' : s.stage ? `stage ${s.stage} of ${STEPS}, ${s.label.toLowerCase()}` : 'nothing public yet'}`;

/** One side's meter and figure, or a plain note where the side does not exist on the chain. */
const StageCell = ({ s }: { s: Chain['accounts'] }) => s.stage === null
  ? <><span className={cx('hm-none')}>Not applicable</span><em>–</em></>
  : <><StageCells stage={s.stage} /><em>{s.stage}/{STEPS}</em></>;

/** Other chains on the same scale, one aligned row each, furthest along first. Each row opens the chain's page. */
export default function Chains() {
  const n = chainsData.chains.length;
  const accounts = chainsData.chains.filter(c => c.accounts.stage === STEPS).length;
  const consensus = chainsData.chains.filter(c => c.consensus.stage === STEPS).length;
  // "One of 20 chains lets", "Two of 20 chains let": the verb agrees with the count, not with "chains".
  const title = `${count(accounts)} of ${n} chains ${accounts === 1 ? 'lets' : 'let'} users hold quantum-safe accounts today. [[${consensus ? `${count(consensus)} ${consensus === 1 ? 'runs' : 'run'} quantum-safe consensus.` : 'None runs quantum-safe consensus.'}]]`;
  return <section id="chains">
    <SectionHead id="chains" title={title}
      sub={`The same six-stage scale, scored twice for each chain: once for user accounts and once for the signatures validators use. Opt-in on mainnet counts as live. Checked against each chain’s own posts and proposals on ${chainsData.checked}.`} />
    <div className={cx('cl')} role="table" aria-label="Post-quantum stage of each chain">
      <div className={cx('cl-head')} role="row">
        <span role="columnheader">Chain</span><span role="columnheader">User accounts</span><span role="columnheader">Consensus</span><span role="columnheader">Where it stands</span>
      </div>
      {rankedChains.map(chain => <Link href={`/pqai/chains/${chain.id}/`} className={cx('cl-row')} role="row" key={chain.id}
        aria-label={`${chain.name}. ${where('Accounts', chain.accounts)}. ${where('Consensus', chain.consensus)}.`}>
        <span className={cx('cl-name')} role="cell"><b>{chain.name}</b><small>{chain.kind}</small></span>
        <span className={cx('cl-stage')} role="cell" title={where('Accounts', chain.accounts)}><small className={cx('cl-lab')}>Accounts</small><StageCell s={chain.accounts} /></span>
        <span className={cx('cl-stage')} role="cell" title={where('Consensus', chain.consensus)}><small className={cx('cl-lab')}>Consensus</small><StageCell s={chain.consensus} /></span>
        <span className={cx('cl-line')} role="cell">{chain.headline}</span>
      </Link>)}
    </div>
    <p className={cx('cl-key')}>Stage 1 is research and {STEPS} is live on mainnet; 0 means nothing public yet. A verification precompile or contract-only path is not counted as a native account type, except where every account is a contract, as on Starknet. Bitcoin has no validator signatures, so its consensus is not scored. Each row opens the chain’s page with its sources.</p>
  </section>;
}
