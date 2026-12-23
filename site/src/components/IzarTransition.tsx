import { izarDecision, pqOrbit, pqPlan } from '@/data/eips';

const consensus = 'https://github.com/ethereum/consensus-specs';
const snapshot = `${consensus}/blob/b0ed6f5e2ab2394043b97d2c45f70fc1d4f79dc5`;
const izar = `${snapshot}/specs/izar`;

export function IzarTransition() {
  return (
    <div className="space-y-3 text-sm leading-relaxed [&_a]:text-eth-teal [&_a]:underline">
      <p>
        <strong className="block">Izar headliner</strong>
        On {izarDecision.date}, <a href={izarDecision.url}>{izarDecision.label}</a> selected PQ Orbit.
        The <a href={pqOrbit.specUrl}>EIP-8558</a> specification is still a draft.
        The consensus team <a href={`${consensus}/pull/6044`}>merged the integration</a>.
        The <a href={`${snapshot}/configs/mainnet.yaml#L64-L66`}>mainnet activation epoch</a> remains TBD.
      </p>
      <p>
        A core of large validators and a rotating sample of other validators attest with individual
        leanXMSS signatures. Only core votes count toward fork choice and finality.
        The <a href={pqPlan}>PQ Gasper research path</a> would require leanVM to aggregate votes.
      </p>
      <p>
        <strong className="block">Key migration</strong>
        Izar uses the validator and builder keys registered through{' '}
        <a href="https://eips.ethereum.org/EIPS/eip-8483">Heze’s post-quantum registration system</a>.
        Core developers agreed to stop processing registration requests roughly 1,000 epochs before Izar.
        The maximum effective balance rises to 8,192 ETH.
      </p>
      <p>
        <strong className="block">Development spec</strong>
        The <a href={`${izar}/fork.md`}>transition</a> exits validators without eligible registrations.
        Validators with legacy <a href={`${consensus}/pull/6019`}>0x00 credentials</a> lack an execution
        address and their balances stay locked. Eligible consolidations move stake up to the target’s
        sweep threshold. <a href={`${consensus}/pull/6039`}>Resolving pending consolidation chains</a>{' '}
        remains a proposal.
      </p>
      <p>
        Execution clients relay voluntary exits and sweep threshold updates through{' '}
        <a href={`${izar}/beacon-chain.md#executionrequests`}>execution requests</a>.
        The network keeps <a href={izarDecision.url}>GossipSub</a> as its baseline transport. These changes support the transition
        and add no separate entries to the scheduled count.
      </p>
    </div>
  );
}

export function TransactionAggregation() {
  return (
    <p>
      <strong>EIP-8288 transaction aggregation is a J* candidate pending leanVM readiness.</strong>{' '}
      The <a href={pqPlan}>draft PQ Orbit plan</a> places leanSPHINCS aggregation after Izar.
      August 2027 is a planning estimate under that plan. Core developers have confirmed neither a fork nor a mainnet date
      for this <a href="https://eips.ethereum.org/EIPS/eip-8288">draft proposal</a>.
      Frame transactions remain scheduled for Hegotá.
    </p>
  );
}
