// Both sides share the same grid. An item spans as many tracks as there
// are entries opposite it, so rows line up even for a 3 + 4 split.
export function workBranch(index: number, total: number) {
  const leftCount = Math.floor(total / 2);
  const rightCount = total - leftCount;
  const left = index < leftCount;
  const count = left ? leftCount : rightCount;
  const slot = left ? index : index - leftCount;
  const span = left ? rightCount : Math.max(leftCount, 1);

  // Draw one half of the circuit, mirrored in CSS. The logo sits at (180, 0).
  const y = 270 * ((slot + 0.5) / count - 0.5);
  const distance = Math.abs(y);
  const start = 96 - distance * 0.48;
  const end = 110 + distance * 0.2;
  const path = `M0 ${y} H${start} L${start + distance * 0.65} ${y * 0.35} H${end}`;
  return { left, span, path };
}
