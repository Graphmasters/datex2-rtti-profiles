// Runs in the PDFs only (formats.pdf.scripts in mkdocs.yml). mkdocs-exporter paginates a
// document once MkDocsExporter.render settles: the UML diagrams are drawn first. A diagram that
// fails to draw fails the build.
window.MkDocsExporter = {
  render: () => window.mermaidRendered,
};
