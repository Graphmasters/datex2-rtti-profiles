# Contributing

German: [CONTRIBUTING_de.md](CONTRIBUTING_de.md)

Issues and pull requests are welcome.

## Before you open a pull request

Run the same checks as the CI from the repository root:

```bash
test -z "$(gofmt -l .)" && go test --race ./... && golangci-lint run
```

- `schemas/` is a separate Go module with the DATEX II schemas, the code generator and the schema tests,
  so the commands above skip it. Run `go test --race ./...` and `golangci-lint run` in that directory
  too, with `DATEX2_REQUIRE_XMLLINT=1` set for the tests.
- Generated code (`datex2v3/`, `datex2v2/`, the conformance tables and the generated UML blocks in
  `docs/`) is never edited by hand. Change the generator in `schemas/internal/gen/` or its inputs
  and run `go generate ./...` in `schemas/`. A test there fails when generated files are out of date.
- New or changed behaviour ships with unit tests.
- Test inputs are hand-written. Do not add DATEX II data from a publisher.
- Every Markdown file has a German twin with the suffix `_de` (`README.md` and `README_de.md`). A
  test fails when one is missing.
- The scripts of the documentation site (Mermaid, highlight.js) are bundled with Vite from `docs/web/`.
  Run `npm ci --ignore-scripts --prefix docs/web && npm run build --prefix docs/web` with Node 22.12 or
  later before you build the site. The bundle is not committed.
- The documentation site builds with `mkdocs build --strict` (see `docs/requirements.txt`). The
  build also prints the English and German PDFs with Chromium: install it once with
  `playwright install chromium-headless-shell`, or skip the PDFs with `MKDOCS_EXPORTER_PDF=false`.

## Licence

By contributing you agree that your contribution is licensed under the Apache License 2.0.
