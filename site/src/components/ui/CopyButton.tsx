'use client';

import { useEffect, useRef, useState } from 'react';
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

export default function CopyButton({
  text,
  description,
  className = 'btn',
  compact = false,
}: {
  text: string;
  description?: string;
  className?: string;
  compact?: boolean;
}) {
  const attempt = useRef(0);
  const [feedback, setFeedback] = useState<{ id: number; copied: boolean } | null>(null);

  useEffect(() => {
    if (!feedback) return;
    const timer = window.setTimeout(() => setFeedback(null), 2200);
    return () => window.clearTimeout(timer);
  }, [feedback]);

  async function copy() {
    const id = ++attempt.current;
    const copied = await copyCommand(text);
    if (id === attempt.current) setFeedback({ id, copied });
  }

  const label = !feedback ? 'Copy' : feedback.copied ? 'Copied' : 'Select text to copy';
  return (
    <button
      type="button"
      className={className}
      onClick={copy}
      title={compact ? (feedback ? label : 'Copy path') : undefined}
      aria-describedby={description}
      aria-live="polite"
      aria-atomic="true"
      data-copied={feedback?.copied}
    >
      {feedback?.copied === false ? (
        compact ? (
          <>
            <span aria-hidden="true">!</span>
            <span className="sr-only">{label}</span>
          </>
        ) : (
          label
        )
      ) : (
        <>
          <CopyIcon key={feedback?.id} copied={!!feedback} />
          <span className={compact ? 'sr-only' : undefined}>{compact ? `${label} path ${text}` : label}</span>
        </>
      )}
    </button>
  );
}
