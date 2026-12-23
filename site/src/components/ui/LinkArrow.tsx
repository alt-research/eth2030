// Keep the square axis-aligned. Only the shaft and tip use the local x-axis.
const directions = {
  'up-right': { x: 2, y: 11, axis: 'translate(6.25 9.75) rotate(-45)' },
  right: { x: 1, y: 6.5, axis: 'translate(5.5 8)' },
  left: { x: 12, y: 6.5, axis: 'translate(10.5 8) rotate(180)' },
  up: { x: 6.5, y: 12, axis: 'translate(8 10.5) rotate(-90)' },
  down: { x: 6.5, y: 1, axis: 'translate(8 5.5) rotate(90)' },
};

type LinkArrowProps = {
  className?: string;
  direction?: keyof typeof directions;
};

export default function LinkArrow({ className, direction = 'up-right' }: LinkArrowProps) {
  const { x, y, axis } = directions[direction];
  return (
    <span
      aria-hidden="true"
      className={className ? `link-arrow ${className}` : 'link-arrow'}
      data-direction={direction}
    >
      <svg viewBox="0 0 16 16" width="1em" height="1em" fill="currentColor">
        <rect x={x} y={y} width="3" height="3" />
        <g transform={axis}>
          <path className="arrow-shaft" d="M0 -1H8V1H0Z" />
          <path
            className="arrow-tip"
            d={
              direction === 'up-right'
                ? 'M1.8 -6.4H4.6L11 0 4.6 6.4H1.8L7.2 1H6V-1H7.2Z'
                : 'M.5 -6H3.5L9.5 0 3.5 6H.5L6.5 0Z'
            }
          />
        </g>
      </svg>
    </span>
  );
}
