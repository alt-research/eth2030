type LinkArrowProps = {
  className?: string;
  direction?: 'up-right' | 'right';
};

export default function LinkArrow({ className, direction }: LinkArrowProps) {
  return (
    <span
      aria-hidden="true"
      className={className ? `link-arrow ${className}` : 'link-arrow'}
      data-direction={direction}
    />
  );
}
