// Entry point of the scripts of the documentation site.
import "highlight.js/styles/github.css";
import { highlightCode } from "./highlight.js";
import { renderDiagrams } from "./diagrams.js";

// A module script runs once the document is parsed.
highlightCode();

// Settles once every diagram is drawn. The PDF build waits for it before it paginates
// (docs/exporter/pdf.js).
window.mermaidRendered = renderDiagrams();
