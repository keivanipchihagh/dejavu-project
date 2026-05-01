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
 * dangerouslySetInnerHTML, so this is XSS-safe by default.
 */
export default function Markdown({ children, className, inline = false }) {
  if (!children) return null;
  return (
    <div className={cx(inline ? styles.inline : styles.block, className)}>
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        components={{
          a: ({ node, ...props }) => (
            <a {...props} target="_blank" rel="noreferrer noopener" />
          ),
        }}
      >
        {children}
      </ReactMarkdown>
    </div>
  );
}
