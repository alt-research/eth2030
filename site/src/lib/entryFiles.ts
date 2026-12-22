// Directories and glob patterns point to the containing tree. Keep the
// original path for display and copying, including the wildcard.
export function sourceReference(file: string) {
  const path = `pkg/${file}`;
  const folder = path.endsWith('/');
  const pattern = path.includes('*');
  const target = pattern ? path.slice(0, path.lastIndexOf('/')) : path.replace(/\/$/, '');
  const split = path.lastIndexOf('/', path.length - 2) + 1;
  return {
    path,
    directory: path.slice(0, split),
    name: path.slice(split),
    folder,
    pattern,
    destination: `${folder || pattern ? 'tree' : 'blob'}/master/${target}`,
  };
}
