# Mitwirken

English: [CONTRIBUTING.md](CONTRIBUTING.md)

Issues und Pull Requests sind willkommen.

## Bevor du einen Pull Request öffnest

Führe im Wurzelverzeichnis dieselben Prüfungen aus wie die CI:

```bash
test -z "$(gofmt -l .)" && go test --race ./... && golangci-lint run
```

- `schemas/` ist ein eigenes Go-Modul mit den DATEX-II-Schemas, dem Codegenerator und den Schematests,
  die Befehle oben lassen es also aus. Führe `go test --race ./...` und `golangci-lint run` auch in diesem Verzeichnis aus, mit
  gesetztem `DATEX2_REQUIRE_XMLLINT=1` für die Tests.
- Erzeugter Code (`datex2v3/`, `datex2v2/`, die Konformitätstabellen und die erzeugten UML-Blöcke in
  `docs/`) wird nie von Hand bearbeitet. Ändere den Generator in `schemas/internal/gen/` oder seine
  Eingaben und führe `go generate ./...` in `schemas/` aus. Ein Test dort schlägt fehl, wenn erzeugte Dateien veraltet sind.
- Neues oder geändertes Verhalten kommt mit Unit-Tests.
- Testeingaben sind von Hand geschrieben. Füge keine DATEX-II-Daten von Herausgebern hinzu.
- Jede Markdown-Datei hat einen deutschen Zwilling mit der Endung `_de` (`README.md` und
  `README_de.md`). Ein Test schlägt fehl, wenn einer fehlt.
- Die Skripte der Dokumentationsseite (Mermaid, highlight.js) bündelt Vite aus `docs/web/`. Führe vor
  dem Bauen der Seite `npm ci --ignore-scripts --prefix docs/web && npm run build --prefix docs/web` mit
  Node 22.12 oder neuer aus. Das Bündel wird nicht eingecheckt.
- Die Dokumentationsseite baut mit `mkdocs build --strict` (siehe `docs/requirements.txt`). Der
  Build druckt auch die englische und die deutsche PDF mit Chromium: einmal mit
  `playwright install chromium-headless-shell` installieren oder die PDFs mit
  `MKDOCS_EXPORTER_PDF=false` auslassen.

## Lizenz

Mit deinem Beitrag stimmst du zu, dass er unter der Apache License 2.0 steht.
