// Highlights the code blocks. pymdownx.highlight (use_pygments: false) writes
// <pre class="highlight"><code class="language-json">…</code></pre>. Only blocks that name their
// language are highlighted, so highlight.js never guesses one. Mermaid fences
// (<pre class="mermaid">) are left to mermaid-init.js.
hljs.configure({ cssSelector: 'pre:not(.mermaid) > code[class*="language-"]' });
hljs.highlightAll();
