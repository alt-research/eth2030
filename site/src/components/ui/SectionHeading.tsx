type SectionHeadingProps = {
  number: string;
  title: string;
};

export default function SectionHeading({ number, title }: SectionHeadingProps) {
  return (
    <h2 className="home-heading display">
      <span aria-hidden="true">{number}</span>
      {title}
    </h2>
  );
}
