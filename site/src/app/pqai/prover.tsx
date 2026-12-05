import { tracker } from '@/lib/pqai';
import Rich, { Ext } from './Rich';
import { Bars, BlockHead, Figure, Fold, Pic, SectionHead } from './parts';
import { cx } from './cx';

const P = tracker.prover;
const L = tracker.links;

function Timing() {
  return <>
    <Figure kicker="The interval" title="A 16-core laptop fits the one-second interval. [[Four cores do not.]]"
      dek="Time for one aggregation step on a CPU, against the 1,000 ms interval a mempool node is expected to keep. The first two rows are measured, the last two are modelled."
      src={`Source: [leanVM README](${L.leanvm}), measured on an M4 Max laptop with 16 cores; [networking simulation](${L.simulation}) for the merge, modelled.`}>
      <Bars chart={P.stepChart} />
    </Figure>
    <BlockHead title="Published measurements" note="all on CPUs" />
    <div className={cx('tablewrap')} tabIndex={0} role="region" aria-label="Published prover measurements">
      <table>
        <thead><tr><th>Work</th><th>Hardware</th><th>Result</th><th>Source</th></tr></thead>
        <tbody>
          {P.rows.map(row => <tr key={row.work}>
            <th scope="row">{row.work}</th><td data-l="Hardware">{row.hardware}</td><td className={cx('num')} data-l="Result">{row.result}</td>
            <td data-l="Source"><Ext href={row.source.url}>{row.source.label}</Ext></td>
          </tr>)}
        </tbody>
      </table>
    </div>
  </>;
}

function Capacity() {
  return <>
    <p className={cx('lead')}>{P.capacityLead}</p>
    <Figure kicker="The block" title="Aggregation lifts a block from a few hundred post-quantum transfers to [[about 1,000]]"
      dek="Single-signature transfers that fit in one block at mainnet’s 60M gas limit. The lighter end of a bar is the range across prototypes."
      src={`Source: [ethrex’s comparison](${L.ethrex}), measured at a 200M gas limit and scaled linearly to 60M.`}>
      <Bars chart={P.capChart} />
    </Figure>
    <div className={cx('tablewrap')} tabIndex={0} role="region" aria-label="Block capacity by transaction type">
      <table>
        <thead><tr><th>Transaction</th><th>Gas each</th><th>Fits at 60M gas, mainnet at the snapshot</th><th>Fits at 200M gas, test setting</th><th>Proving on 16 CPU cores</th></tr></thead>
        <tbody>
          {P.capacityRows.map(row => <tr key={row.tx}>
            <th scope="row">{row.tx}</th><td data-l="Gas each">{row.gas}</td><td className={cx('num')} data-l="At 60M">{row.at60}</td>
            <td className={cx('num')} data-l="At 200M">{row.at200}</td><td data-l="To prove">{row.proving}</td>
          </tr>)}
        </tbody>
      </table>
    </div>
    <p className={cx('note')}><Rich text={P.capacityNote} /></p>
  </>;
}

const CAVEATS = [
  `CPU class matters more than GPU. The [networking simulation](${L.simulation}) modelled a merge of seven proofs at 783 ms on leanVM’s benchmark laptop and 2,252 ms on four cores of a mid-range laptop chip. On the slower machine the one-second interval held signature traffic and no load that included privacy proofs. The authors ask the EIP to name the prover its interval assumes.`,
  `The prover keeps getting faster. That simulation priced a 2-to-1 fold at 303 ms from an October build; the [leanVM README](${L.leanvm}) reported 0.13 s at the snapshot.`,
  'Parameter sets are not final and the README’s numbers use a prover it flags as experimental, so every figure here will move.',
  'No GPU benchmark for leanVM has been published. The sources show a GPU is not needed. They do not show that one would not help.',
  `Proving rate caps how many post-quantum transactions a builder can include (about 400 signatures per second of proving in [ethrex’s tests](${L.ethrex})), so builders have a reason to buy faster hardware. Whether that turns into GPUs is speculation, not something a source says.`,
];

/** Who has to supply the computing power under EIP-8288, with the measurements behind folds. */
export default function Prover() {
  return <section id="prover">
    <SectionHead id="prover" title="Does it need [[special hardware?]]" sub="Folding many signatures into one proof takes computing power. This section says who has to supply it." />
    <div className={cx('answer')}>
      <div className={cx('answer-big', 'hl')}>No GPU.</div>
      <p><Rich text={P.answer} /></p>
    </div>
    <BlockHead title="Who needs what" note="under EIP-8288" />
    <ul className={cx('ledger')}>
      {P.roles.map(role => <li className={cx('lcard', role.tone)} key={role.role}>
        <div className={cx('llabel')}>{role.note}</div><h4>{role.role}</h4><p><Rich text={role.text} /></p>
      </li>)}
    </ul>
    <Figure kicker="The path" title="Many signatures in, [[one proof out]]" dek="Who does what between a wallet and a block under EIP-8288."
      src={`Source: [EIP-8288](${L.eip8288}) and the roles described above.`}>
      <Pic name="flow" />
    </Figure>
    <BlockHead title="The detail" note="open what you need" />
    <Fold title="Can an ordinary computer keep up?" note="Timings and published measurements" open><Timing /></Fold>
    <Fold title="How many transactions fit in a block" note="Capacity with and without aggregation" id="capacity"><Capacity /></Fold>
    <Fold title="What happens at 10,000 transactions" note="When one machine stops being enough" id="prover-10k">
      <p className={cx('lead')}>{P.tenKLead}</p>
      <ul className={cx('open')}>{P.tenK.map(text => <li key={text}><Rich text={text} /></li>)}</ul>
    </Fold>
    <Fold title="Where the answer could tighten" note="Five caveats">
      <ul className={cx('open')}>{CAVEATS.map(text => <li key={text}><Rich text={text} /></li>)}</ul>
    </Fold>
  </section>;
}
