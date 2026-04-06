import { tryParseJson } from '../utils';

interface JsonViewerProps {
  content: string;
  maxHeight?: string;
}

function SyntaxHighlightedJson({ data }: { data: unknown }) {
  const jsonString = JSON.stringify(data, null, 2);

  return (
    <pre className="text-xs font-mono whitespace-pre-wrap break-all leading-relaxed">
      {jsonString.split('\n').map((line, i) => (
        <HighlightedLine key={i} line={line} />
      ))}
    </pre>
  );
}

function HighlightedLine({ line }: { line: string }) {
  const parts: { text: string; color: string }[] = [];
  const regex =
    /("(?:[^"\\]|\\.)*")\s*:/g;

  let lastIndex = 0;
  let match;

  while ((match = regex.exec(line)) !== null) {
    if (match.index > lastIndex) {
      parts.push({ text: line.slice(lastIndex, match.index), color: 'text-gray-300' });
    }
    parts.push({ text: match[1], color: 'text-gray-100' });
    parts.push({ text: ':', color: 'text-gray-500' });
    lastIndex = regex.lastIndex;
  }

  if (lastIndex < line.length) {
    const remainder = line.slice(lastIndex);
    // Color values
    const valueParts = colorizeValue(remainder);
    parts.push(...valueParts);
  }

  return (
    <span>
      {parts.map((p, i) => (
        <span key={i} className={p.color}>
          {p.text}
        </span>
      ))}
    </span>
  );
}

function colorizeValue(text: string): { text: string; color: string }[] {
  const trimmed = text.trim();

  if (trimmed.startsWith('"')) {
    return [{ text, color: 'text-green-400' }];
  }
  if (trimmed === 'true' || trimmed === 'false') {
    return [{ text, color: 'text-yellow-400' }];
  }
  if (trimmed === 'null') {
    return [{ text, color: 'text-gray-500' }];
  }
  if (/^-?\d+(\.\d+)?([eE][+-]?\d+)?$/.test(trimmed)) {
    return [{ text, color: 'text-blue-400' }];
  }
  return [{ text, color: 'text-gray-300' }];
}

export function JsonViewer({ content, maxHeight = 'max-h-64' }: JsonViewerProps) {
  const parsed = tryParseJson(content);

  return (
    <div
      className={`bg-[#0a0a12] border border-[#1a1a2a] rounded p-3 overflow-auto ${maxHeight} font-mono text-xs`}
    >
      {parsed !== null ? (
        <SyntaxHighlightedJson data={parsed} />
      ) : (
        <pre className="whitespace-pre-wrap break-all text-gray-300 text-xs leading-relaxed">
          {content}
        </pre>
      )}
    </div>
  );
}
