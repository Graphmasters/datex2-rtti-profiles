// Renders the UML diagrams. pymdownx.superfences turns ```mermaid fences into
// <pre class="mermaid"><code>…</code></pre>. Mermaid parses the element's HTML, so the <code>
// wrapper would be a syntax error: the diagram source is moved out of it first.

// Mermaid scales class diagrams to the column width, which makes wide ones illegible. They are
// set to their natural size instead; site.css lets them scroll sideways.
function naturalSize(nodes) {
  nodes.forEach((node) => {
    const svg = node.querySelector("svg");
    const box = svg && svg.viewBox && svg.viewBox.baseVal;
    if (box && box.width > 0) {
      svg.setAttribute("width", String(Math.ceil(box.width)));
      svg.setAttribute("height", String(Math.ceil(box.height)));
      svg.style.maxWidth = "none";
    }
  });
}

export async function renderDiagrams() {
  const nodes = document.querySelectorAll("pre.mermaid");
  if (nodes.length === 0) {
    return;
  }

  // Only pages with a diagram load Mermaid.
  const { default: mermaid } = await import("mermaid");
  mermaid.initialize({ startOnLoad: false, securityLevel: "strict", theme: "neutral" });
  nodes.forEach((node) => {
    node.textContent = node.textContent;
  });
  await mermaid.run({ nodes });
  naturalSize(nodes);
}
