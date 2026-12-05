interface TerminalBlockProps {
  commands: { comment: string; command: string }[];
}

/** Shell commands with their comments, in a plain code panel. */
export default function TerminalBlock({ commands }: TerminalBlockProps) {
  return (
    <div className="terminal">
      <div className="terminal-in">
        {commands.map((cmd, i) => (
          <div key={i} className="mb-3 last:mb-0">
            <div className="cmt">{cmd.comment}</div>
            <div className="cmd">
              <b aria-hidden="true">$</b>
              {cmd.command}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
