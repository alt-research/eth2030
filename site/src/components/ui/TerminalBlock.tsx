'use client';

import { useId } from 'react';
import CopyButton from './CopyButton';

function Command({ comment, command }: { comment: string; command: string }) {
  const description = useId();
  return (
    <div className="command">
      <div>
        <p id={description}>{comment}</p>
        <code>
          {command.includes('\n')
            ? command.split('\n').map((line, i) => (
                <span key={i}>
                  {i > 0 && '\n'}
                  {line.split(/(--?[a-z-]+|="?|:)/).map((token, j) => {
                    if (token.startsWith('-')) return <span key={j} className="whitespace-nowrap">{token}</span>;
                    if (token === ':' || token.startsWith('=')) return <span key={j}>{token}<wbr /></span>;
                    return token;
                  })}
                </span>
              ))
            : command}
        </code>
      </div>
      <CopyButton text={command} description={description} />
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
