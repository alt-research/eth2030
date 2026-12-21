'use client';

import { useEffect, useState } from 'react';

function Command({ comment, command }: { comment: string; command: string }) {
  const [label, setLabel] = useState('Copy');
  useEffect(() => {
    if (label === 'Copy') return;
    const timer = window.setTimeout(() => setLabel('Copy'), 2200);
    return () => window.clearTimeout(timer);
  }, [label]);

  async function copy() {
    try {
      await navigator.clipboard.writeText(command);
      setLabel('Copied');
    } catch {
      setLabel('Select text to copy');
    }
  }
  return (
    <div className="command">
      <div>
        <p>{comment}</p>
        <code>{command}</code>
      </div>
      <button className="btn" onClick={copy} aria-live="polite">
        {label}
      </button>
    </div>
  );
}

export default function TerminalBlock({ commands }: { commands: { comment: string; command: string }[] }) {
  return (
    <div className="terminal">
      {commands.map((cmd) => (
        <Command key={cmd.command} {...cmd} />
      ))}
    </div>
  );
}
