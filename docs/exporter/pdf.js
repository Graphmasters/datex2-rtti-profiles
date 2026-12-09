// Runs in the PDFs only (formats.pdf.scripts in mkdocs.yml). mkdocs-exporter paginates a
// document once MkDocsExporter.render settles.

// Where inline code may wrap: after a "/" and between the words of a camelCase name, so
// SituationRecord/management/lifeCycleManagement wraps as Situation|Record/|management/|life|
// Cycle|Management. pdf.css lets inline code wrap at all. A <wbr> adds no character, so text
// copied from the PDF stays the same.
const BREAKS = /(?<=\/)|(?<=[a-z0-9])(?=[A-Z])/;

function addWordBreaks() {
  document.querySelectorAll(":not(pre) > code").forEach((code) => {
    if (code.children.length > 0) {
      return;
    }

    const parts = code.textContent.split(BREAKS);

    if (parts.length < 2) {
      return;
    }

    code.textContent = parts[0];
    parts.slice(1).forEach((part) => {
      code.append(document.createElement("wbr"), part);
    });
  });
}

window.MkDocsExporter = {
  // The UML diagrams are drawn first. A diagram that fails to draw fails the build.
  render: async () => {
    addWordBreaks();
    await window.mermaidRendered;
  },
};
