type NetworkCheck = { name: string; link: string; state: string };

// The audit stores check names with a trailing profile in parentheses.
// Match the run as well, since proof jobs use the same naming convention.
export function devnetJob(checks: NetworkCheck[], run: number, profile: string) {
  return checks.find(
    (check) =>
      check.state === 'SUCCESS' &&
      check.link.includes(`/actions/runs/${run}/job/`) &&
      check.name.endsWith(`(${profile})`),
  )?.link;
}
