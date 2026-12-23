// Per unit of gas. The example slider stops at the cap because a higher
// base fee would make the transaction ineligible for inclusion.
export const feeCap = 30;
export const tipCap = 3;

export function feeSplit(base: number) {
  const tip = Math.min(tipCap, feeCap - base);
  return { tip, paid: base + tip, unused: feeCap - base - tip };
}
