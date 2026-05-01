import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import { cx } from '../../lib/classNames';
import styles from './Markdown.module.css';

/**
 * Renders markdown content with our typography. Used for indicator and
 * strategy descriptions returned by artemis. Disables raw HTML and
 * forces external links to open in a new tab.
 *
 * `react-markdown` runs the input through a parser, never through
 * dangerouslySetInnerHTML, so this is XSS-safe by default — but a
 * `[click](javascript:...)` link would still execute, so href is
 * gated to http/https/mailto/relative.
 */
export default function Markdown({ children, className, inline = false }) {
  if (!children) return null;
  return (
    <div className={cx(inline ? styles.inline : styles.block, className)}>
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        components={{
          a: ({ node: _node, href, ...props }) => (
            <a {...props} href={safeHref(href)} target="_blank" rel="noreferrer noopener" />
          ),
        }}
      >
        {children}
      </ReactMarkdown>
    </div>
  );
}

function safeHref(href) {
  if (!href) return undefined;
  const trimmed = String(href).trim();
  if (!trimmed) return undefined;
  if (trimmed.startsWith('/') || trimmed.startsWith('#') || trimmed.startsWith('?')) return trimmed;
  try {
    const url = new URL(trimmed, 'http://_');
    if (url.protocol === 'http:' || url.protocol === 'https:' || url.protocol === 'mailto:') {
      return trimmed;
    }
  } catch {
    return undefined;
  }
  return undefined;
}
