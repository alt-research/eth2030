'use client';

import { useState, type CSSProperties, type ReactNode } from 'react';
import { feeCap, feeSplit, tipCap } from '@/lib/feeExample';
import { cyan, Drawing, gold, Route, violet } from './Drawing';
import styles from './overview.module.css';

function Switch({
  label,
  options,
  index,
  select,
}: {
  label: string;
  options: string[];
  index: number;
  select: (index: number) => void;
}) {
  return (
    <div role="group" aria-label={label} className={styles.switch}>
      {options.map((option, i) => (
        <button key={option} type="button" aria-pressed={index === i} onClick={() => select(i)}>
          {option}
        </button>
      ))}
    </div>
  );
}

function Example({
  controls,
  caption,
  label,
  children,
}: {
  controls: ReactNode;
  caption: string;
  label: string;
  children: ReactNode;
}) {
  return (
    <>
      <div className={styles.controls}>
        {controls}
        <p role="status">{caption}</p>
      </div>
      <Drawing label={label}>{children}</Drawing>
    </>
  );
}

export function Fees() {
  const [base, setBase] = useState(18);
  const { tip, paid, unused } = feeSplit(base);
  const amounts = [base, tip, unused];
  return (
    <Example
      controls={
        <>
          <label htmlFor="base-fee">
            Base fee <b>{base} gwei</b>
          </label>
          <input
            id="base-fee"
            type="range"
            min="1"
            max={feeCap}
            value={base}
            style={{ '--position': ((base - 1) / (feeCap - 1)) * 100 + '%' } as CSSProperties}
            aria-valuetext={base + ' gwei per gas'}
            onChange={(e) => setBase(e.target.valueAsNumber)}
          />
        </>
      }
      caption={`You pay ${paid} gwei per gas. ${tip === 0 ? 'The base fee uses the entire cap, leaving no room for a tip.' : tip < tipCap ? 'Only ' + tip + ' gwei remains for the tip.' : 'The recipient gets the full ' + tipCap + ' gwei tip.'}`}
      label={`Fee cap ${feeCap} gwei per gas, maximum tip ${tipCap}. Base fee ${base}, tip ${tip}, unused ${unused}.`}
    >
      <defs>
        <pattern id="unused" width="8" height="8" patternUnits="userSpaceOnUse">
          <path d="M-2 2 2 -2M0 8 8 0M6 10 10 6" stroke="var(--fg-3)" strokeWidth="2" />
        </pattern>
      </defs>
      <text x="24" y="30" textAnchor="start">
        Cap {feeCap} gwei
      </text>
      <text x="496" y="30" textAnchor="end" fill="var(--fg-2)">
        Max tip {tipCap} gwei
      </text>
      <g transform="translate(24 48)">
        <rect width="472" height="42" fill="var(--tint)" />
        <rect width={(472 * base) / feeCap} height="42" fill={cyan} />
        <rect x={(472 * base) / feeCap} width={(472 * tip) / feeCap} height="42" fill={violet} />
        <rect x={(472 * paid) / feeCap} width={(472 * unused) / feeCap} height="42" fill="url(#unused)" />
        {Array.from({ length: feeCap - 1 }, (_, i) => (
          <path key={i} d={`M${(472 * (i + 1)) / feeCap} 0v42`} stroke="var(--panel)" strokeWidth="2" />
        ))}
      </g>
      {['Burned', 'Tip', 'Unspent'].map((label, i) => (
        <g key={label} transform={`translate(${25 + i * 164} 0)`}>
          <rect x="0" y="114" width="12" height="12" fill={[cyan, violet, 'url(#unused)'][i]} />
          <text x="21" y="126" textAnchor="start">
            {label}
          </text>
          <text y="163" className={styles.value} textAnchor="start" fill={[cyan, violet, 'var(--fg)'][i]}>
            {amounts[i]} <tspan className={styles.unit}>gwei</tspan>
          </text>
        </g>
      ))}
    </Example>
  );
}

export function Schedule() {
  const [mode, select] = useState(0);
  const shared = mode === 1;
  const caption = shared
    ? 'Tx 2 also writes A. With this scheduler, Tx 3 waits for the second write before reading A.'
    : 'Tx 1 and Tx 2 write different slots, so they can run together. Tx 3 reads A after Tx 1 writes it.';
  const positions = shared
    ? [
        [93, 90],
        [260, 90],
        [427, 90],
      ]
    : [
        [155, 55],
        [155, 133],
        [365, 55],
      ];
  return (
    <Example
      label={'Example dependency schedule. ' + caption}
      caption={caption}
      controls={
        <Switch
          label="Storage access"
          options={['Separate slots', 'Shared slot']}
          index={mode}
          select={select}
        />
      }
    >
      <g>
        {shared ? (
          <>
            <Route d="M158 90H191" />
            <Route d="M325 90H358" />
          </>
        ) : (
          <>
            <Route d="M219 55H296" />
            <path d="M84 55H58V133H84" stroke={cyan} fill="none" strokeWidth="2" />
            <text x="337" y="139" fill="var(--fg-2)">
              2 parallel writes
            </text>
          </>
        )}
        {positions.map(([x, y], i) => {
          const color = i === 2 ? gold : i === 1 && !shared ? violet : cyan;
          return (
            <g key={i} className={styles.transaction} style={{ transform: `translate(${x}px, ${y}px)` }}>
              <rect
                x="-62"
                y="-30"
                width="124"
                height="60"
                fill="var(--bg)"
                stroke={color}
                strokeWidth="1.5"
              />
              <path d="M-62 -30H-28L-36 -23H-62Z" fill={color} />
              <text y="-5" fill={color} className={styles.mono}>
                TX {i + 1}
              </text>
              <text y="19">{i === 2 ? 'Read A' : i === 1 && !shared ? 'Write B' : 'Write A'}</text>
            </g>
          );
        })}
        {shared && (
          <text x="260" y="158" fill="var(--fg-2)">
            Ordered access to A
          </text>
        )}
      </g>
    </Example>
  );
}

const phases = [
  ['Bid', 'Signed bid', 'A builder offers a payment and commits to a payload hash in a signed bid.'],
  [
    'Block',
    'Beacon block',
    'The proposer selects a bid and publishes a beacon block that includes the signed commitment.',
  ],
  [
    'Reveal',
    'Payload',
    'The builder publishes the execution payload. Nodes check that it matches the commitment.',
  ],
  [
    'Vote',
    'Timeliness vote',
    'The payload timeliness committee reports whether the payload arrived on time.',
  ],
];

export function Auction() {
  const [phase, select] = useState(0);
  return (
    <Example
      caption={phases[phase][2]}
      label={'Builder bid, proposer block, payload reveal and committee vote. ' + phases[phase][2]}
      controls={
        <Switch label="Payload lifecycle" options={phases.map((p) => p[0])} index={phase} select={select} />
      }
    >
      {['Builder', 'Proposer', 'Committee'].map((label, i) => (
        <g key={label} transform={`translate(${68 + i * 192} 0)`}>
          <text y="23">{label}</text>
          <path d="M0 37V152" stroke="var(--line-2)" strokeWidth="1.5" strokeDasharray="5 4" />
        </g>
      ))}
      {phases.map(([, message], i) => {
        const active = i === phase;
        const color = active ? cyan : 'var(--fg-3)';
        if (i === 3) {
          return (
            <g key={message} transform="translate(452 167)">
              <path d="M0 -9 9 0 0 9 -9 0Z" fill={color} />
              <path d="M-15 -9L-24 0L-15 9M15 -9L24 0L15 9" stroke={color} strokeWidth="2" fill="none" />
              <rect x="-219" y="-15" width="175" height="30" fill={active ? cyan : 'var(--panel)'} />
              <text x="-132" y="6" className={active ? styles.inverse : undefined} fill="var(--fg-2)">
                {message}
              </text>
            </g>
          );
        }
        const from = i === 1 ? 260 : 68;
        const to = i === 0 ? 260 : 452;
        return (
          <g key={message} transform={`translate(0 ${56 + i * 38})`}>
            <path
              d={`M${from} 0H${to - 8}`}
              markerEnd="url(#forward)"
              stroke={color}
              strokeWidth={active ? 3 : 1.5}
            />
            <rect x={from - 5} y="-5" width="10" height="10" fill={color} />
            <rect
              x={(from + to) / 2 - 68}
              y="-15"
              width="136"
              height="30"
              fill={active ? cyan : 'var(--panel)'}
            />
            <text
              x={(from + to) / 2}
              y="6"
              className={active ? styles.inverse : undefined}
              fill="var(--fg-2)"
            >
              {message}
            </text>
          </g>
        );
      })}
    </Example>
  );
}

export function Inclusion() {
  const [caseIndex, select] = useState(0);
  const omitted = caseIndex !== 0;
  const blocked = caseIndex === 1;
  const outcome = blocked ? 'Withhold vote' : 'Check passes';
  const color = blocked ? 'var(--signal)' : cyan;
  const caption = [
    'Both listed transactions are in the next block. An attester can vote if the other checks pass.',
    'B is still valid and fits in the remaining gas. Leaving it out prevents this attester from voting for the block.',
    'B needs more gas than remains in the block. Its omission alone does not prevent a vote.',
  ][caseIndex];
  return (
    <Example
      caption={caption}
      label={'The committee lists A and B. ' + caption}
      controls={
        <Switch
          label="Listed transactions"
          options={['Included', 'Omitted', 'No room']}
          index={caseIndex}
          select={select}
        />
      }
    >
      <text x="90" y="29">
        Slot N
      </text>
      <text x="258" y="29">
        Slot N + 1
      </text>
      <text x="430" y="29">
        Attester
      </text>
      <Route d="M154 93H190" />
      <Route d="M323 93H373" tone={color} />
      {[90, 258].map((x, i) => (
        <g key={x} transform={`translate(${x} 49)`}>
          <rect x="-57" width="114" height="88" stroke="var(--fg-3)" strokeWidth="1.5" fill="var(--bg)" />
          {['Tx A', 'Tx B'].map((label, j) => {
            const missing = i === 1 && j === 1 && omitted;
            return (
              <g key={label} transform={`translate(0 ${j * 39 + 8})`}>
                <rect
                  x="-48"
                  width="96"
                  height="33"
                  fill={missing ? 'none' : j ? violet : cyan}
                  stroke={missing ? (blocked ? color : 'var(--fg-3)') : 'none'}
                  strokeWidth="2"
                  strokeDasharray="5 3"
                />
                <text
                  y="23"
                  className={missing ? undefined : styles.inverse}
                  fill={missing && blocked ? color : undefined}
                >
                  {missing ? 'No B' : label}
                </text>
              </g>
            );
          })}
          <text y="118">{i ? 'Block' : 'List'}</text>
        </g>
      ))}
      <g transform="translate(430 93)" stroke={color} fill="var(--bg)" strokeWidth="3">
        <path d="M0 -42 42 0 0 42 -42 0Z" />
        <path
          d={blocked ? 'M-12 -12 12 12M-12 12 12 -12' : 'M-18 0 -5 13 18 -11'}
          strokeWidth="5"
          fill="none"
        />
      </g>
      <text x="430" y="167" fill={color}>
        {outcome}
      </text>
    </Example>
  );
}

export function Frames() {
  const [mode, select] = useState(0);
  const self = mode === 1;
  const rejected = mode === 2;
  const caption = [
    'The sender approves execution, then a paymaster agrees to cover gas. The final frame calls the app.',
    'The sender approves execution and payment together. The app can run without a separate paymaster frame.',
    'The paymaster’s verification frame reverts. This invalidates the transaction before the app call runs.',
  ][mode];
  const prefix = self ? 210 : 303;
  const frames = self
    ? [
        ['Sender', 'Call + gas'],
        ['App', 'Execute'],
      ]
    : [
        ['Sender', 'Allow call'],
        ['Paymaster', rejected ? 'Revert' : 'Allow gas'],
        ['App', rejected ? 'Skipped' : 'Execute'],
      ];
  return (
    <Example
      label={'Example frame order. ' + caption}
      caption={caption}
      controls={
        <Switch
          label="Frame payment"
          options={['Sponsored', 'Self-paid', 'Rejected']}
          index={mode}
          select={select}
        />
      }
    >
      <text x={prefix / 2 + 22} y={32}>
        Validation
      </text>
      <text x={(prefix + 520) / 2} y={32}>
        Execution
      </text>
      <path
        d={`M22 64V48H${prefix + 18}V64M${prefix + 32} 64V48H498V64`}
        fill="none"
        stroke="var(--fg-3)"
        strokeWidth="1.5"
      />
      {frames.map(([role, task], i) => {
        const body = i === frames.length - 1;
        const width = body ? 466 - prefix : self ? 208 : 147;
        const color = body
          ? rejected
            ? 'var(--fg-3)'
            : gold
          : i === 0
            ? cyan
            : rejected
              ? 'var(--signal)'
              : violet;
        return (
          <g key={role} transform={`translate(${body ? prefix + 32 : 22 + i * 154} 75)`}>
            <rect
              width={width}
              height={76}
              fill="var(--bg)"
              stroke={color}
              strokeWidth="2"
              strokeDasharray={body && rejected ? '6 5' : undefined}
            />
            <text x={width / 2} y={30} fill={color}>
              {role}
            </text>
            <text x={width / 2} y={57}>
              {task}
            </text>
          </g>
        );
      })}
    </Example>
  );
}

export function Blobs() {
  const [index, select] = useState(0);
  const mismatch = index === 2;
  const caption = [
    'Hash A identifies the commitment for blob A. The proof lets a node check the blob against this commitment.',
    'The second hash identifies blob B. A node checks each commitment against the hash at the same position.',
    'The first sidecar carries commitment B. It does not match hash A, so the node rejects the mismatched data.',
  ][index];
  return (
    <Example
      label={'Two blob references and their sidecars. ' + caption}
      caption={caption}
      controls={
        <Switch
          label="Trace blob reference"
          options={['Blob A', 'Blob B', 'Mismatch']}
          index={index}
          select={select}
        />
      }
    >
      <text x={92} y={30}>
        Transaction
      </text>
      <text x={350} y={30}>
        Blob sidecars
      </text>
      <path
        d="M19 45H163V168H19ZM231 45H502V168H231Z"
        stroke="var(--line-2)"
        strokeWidth="1.5"
        fill="var(--bg)"
      />
      {['A', 'B'].map((letter, i) => {
        const wrong = mismatch && i === 0;
        const active = index === i || wrong;
        const color = wrong ? 'var(--signal)' : active ? cyan : 'var(--fg-3)';
        return (
          <g key={letter} transform={`translate(0 ${79 + 54 * i})`}>
            <rect x="29" y="-22" width="124" height="44" fill={active ? color : 'var(--tint)'} />
            <text x="91" y="6" className={active ? styles.inverse : undefined}>
              Hash {letter}
            </text>
            {wrong ? (
              <path d="M153 0H175M204 0H251M180 -9 198 9M180 9 198 -9" stroke={color} strokeWidth="3" />
            ) : (
              <path
                d="M153 0H251"
                stroke={color}
                strokeDasharray={active ? undefined : '4 4'}
                strokeWidth="2"
              />
            )}
            <path d="M250 0H291" stroke={color} strokeWidth="2" />
            <path d="M241 0 254 -13 267 0 254 13Z" fill={active ? violet : color} />
            {Array.from({ length: 21 }, (_, n) => (
              <rect
                key={n}
                width="9"
                height="10"
                x={292 + (n % 7) * 12}
                y={Math.floor(n / 7) * 13 - 18}
                fill={active ? color : 'var(--line-2)'}
              />
            ))}
            <text x="434" y="6" fill={active ? color : 'var(--fg-2)'}>
              Blob {wrong ? 'B' : letter}
            </text>
          </g>
        );
      })}
    </Example>
  );
}
