'use client';

import { useEffect, useId, useRef, useState } from 'react';
import { copyCommand } from '@/lib/copyCommand';

function CopyIcon({ copied }: { copied: boolean }) {
  return (
    <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
      {copied ? (
        <path className="copy-check" d="M1.5 8 6 12.5 14.5 4" pathLength="1" strokeWidth="2.4" />
      ) : (
        <path d="M10 3V1H1V10H3 M5 5H12L15 8V15H5Z" />
      )}
    </svg>
  );
}

function Command({ comment, command }: { comment: string; command: string }) {
  const description = useId();
  const attempt = useRef(0);
  const [feedback, setFeedback] = useState<{ id: number; copied: boolean } | null>(null);

  useEffect(() => {
    if (!feedback) return;
    const timer = window.setTimeout(() => setFeedback(null), 2200);
    return () => window.clearTimeout(timer);
  }, [feedback]);

  async function copy() {
    const id = ++attempt.current;
    const copied = await copyCommand(command);
    if (id === attempt.current) setFeedback({ id, copied });
  }

  return (
    <div className="command">
      <div>
        <p id={description}>{comment}</p>
        <code>{command}</code>
      </div>
      <button
        type="button"
        className="btn"
        onClick={copy}
        aria-describedby={description}
        aria-live="polite"
        aria-atomic="true"
        data-copied={feedback?.copied}
      >
        {feedback?.copied === false ? (
          'Select text to copy'
        ) : (
          <>
            <CopyIcon key={feedback?.id} copied={!!feedback} />
            <span>{feedback ? 'Copied' : 'Copy'}</span>
          </>
        )}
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
