export default function LinkArrow({ className }: { className?: string }) {
  return <span aria-hidden="true" className={className ? `link-arrow ${className}` : 'link-arrow'} />;
}
