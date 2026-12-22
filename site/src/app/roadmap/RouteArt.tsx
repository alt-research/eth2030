import styles from './roadmap.module.css';

// Parallel traces converge on the same facets as the ETH2030 mark.
export default function RouteArt() {
  return (
    <svg className={styles.art} viewBox="0 0 720 200" aria-hidden="true" fill="currentColor">
      <defs>
        <pattern id="route-dots" width="8" height="8" patternUnits="userSpaceOnUse">
          <circle cx="4" cy="4" r="1" />
        </pattern>
        <g id="route-stop" stroke="currentColor" strokeWidth="3">
          <rect x="-6" y="-6" width="12" height="12" fill="var(--yellow)" />
        </g>
        <path id="route-in" d="M48 100H132L178 54H270L316 100H356" />
        <path id="route-out" d="M500 100H544L604 40H728" />
      </defs>
      <path
        fill="url(#route-dots)"
        d="M184 0H400L338 76H232L184 28ZM104 200L208 96H334L398 200ZM476 0H720V76L596 200H476L548 98Z"
        opacity=".45"
      />
      <g fill="none" stroke="currentColor" strokeLinejoin="bevel">
        <path
          strokeWidth="1.5"
          d="M70 74H122L168 28H280L326 74H342L408 -6M22 126H116L156 166H260L300 126H342L408 206M528 74L462 -6M528 126L462 206M520 72H546L624 -6M520 128H566L616 178H730"
        />
        <path
          strokeWidth="4"
          d="M140 -8L182 34H276L322 80H344L410 0M188 206L230 164H274L312 126H336M524 86H544L606 24H644L674 -6M520 114H570L618 162H732"
        />
        <path
          strokeWidth="2"
          d="M116 87H126L172 41H276L322 87H356M82 113H136L174 151H264L302 113H356M510 92H542L602 32H646L680 -2M510 108H572L620 154H732M566 94L604 56H644L682 94H734M660 68L686 42H732"
        />
        <g strokeWidth="7">
          <use href="#route-in" />
          <use href="#route-out" />
          <path d="M168 102L204 138H260L286 112M492 206L548 150H588L644 206M578 100H644L686 142H730" />
        </g>
        <g className={styles.pulse} stroke="var(--yellow)" strokeWidth="3">
          <use href="#route-in" />
          <use href="#route-out" />
        </g>
      </g>
      <use href="#route-stop" x="180" y="54" />
      <use href="#route-stop" x="270" y="54" />
      <use href="#route-stop" x="224" y="138" />
      <use href="#route-stop" x="544" y="100" />
      <use href="#route-stop" x="644" y="40" />
      <use href="#route-stop" x="644" y="100" />
      <path d="M40 94H52V106H40ZM66 70H74V78H66ZM18 122H26V130H18ZM112 83H120V91H112ZM78 109H86V117H78ZM162 96H174V108H162ZM280 106H292V118H280ZM572 94H584V106H572Z" />
      <g className={styles.terminals}>
        <path fill="var(--yellow)" d="M0 0H336V89H326V110H306V124H338V200H0Z" />
        <path d="M332 70H340V78H332ZM332 76H340V84H332ZM332 83H340V91H332ZM320 94H332V106H320ZM302 109H310V117H302ZM302 122H310V130H302Z" />
      </g>
      <g transform="translate(348 20) scale(.625)">
        <path d="M128 0 24 120 50 134 128 44ZM128 66 63 141 89 155 128 110ZM128 132 102 162 128 176ZM24 144 128 200 128 256Z" />
        <path d="M128 0 232 120 128 76ZM128 200 232 144 128 256Z" fillOpacity=".8" />
        <path d="M128 76 232 120 128 176Z" fillOpacity=".6" />
      </g>
    </svg>
  );
}
