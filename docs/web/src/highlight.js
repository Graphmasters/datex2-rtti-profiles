// Highlights the code blocks. pymdownx.highlight (use_pygments: false) writes
// <pre class="highlight"><code class="language-json">…</code></pre>. Only blocks that name their
// language are highlighted, so highlight.js never guesses one. Mermaid fences
// (<pre class="mermaid">) are left to diagrams.js.
import hljs from "highlight.js/lib/core";
import bash from "highlight.js/lib/languages/bash";
import go from "highlight.js/lib/languages/go";
import json from "highlight.js/lib/languages/json";
import plaintext from "highlight.js/lib/languages/plaintext";
import xml from "highlight.js/lib/languages/xml";
import yaml from "highlight.js/lib/languages/yaml";

// The languages of the documentation. highlight.js warns in the console about any other.
hljs.registerLanguage("bash", bash);
hljs.registerLanguage("go", go);
hljs.registerLanguage("json", json);
hljs.registerLanguage("plaintext", plaintext); // also "text"
hljs.registerLanguage("xml", xml);
hljs.registerLanguage("yaml", yaml);

export function highlightCode() {
  hljs.configure({ cssSelector: 'pre:not(.mermaid) > code[class*="language-"]' });
  hljs.highlightAll();
}
