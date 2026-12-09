"""MkDocs hooks of the PDF build (hooks in mkdocs.yml).

mkdocs-exporter prints every page to a PDF of its own (`<page>/index.pdf`) and combines them
into the books (`pdf/datex2-rtti-profiles-en.pdf`, `pdf/datex2-rtti-profiles-de.pdf`). Only the
books are published: the PDFs of the pages are deleted once the books are written.
"""

from __future__ import annotations

import os

from mkdocs.config.defaults import MkDocsConfig
from mkdocs.plugins import event_priority
from mkdocs.structure.pages import Page

_page_pdfs: list[str] = []
"""The PDFs of the pages written by this build."""


def on_pre_build(*, config: MkDocsConfig) -> None:
    """Forgets the PDFs of the previous build (mkdocs serve keeps this module)."""

    _page_pdfs.clear()


def on_post_page(output: str, *, page: Page, config: MkDocsConfig) -> str:
    """Records where the exporter writes the page's PDF, if it writes one."""

    pdf = getattr(page, "formats", {}).get("pdf")

    if pdf:
        _page_pdfs.append(pdf["path"])

    return output


@event_priority(-200)  # After mkdocs-exporter (-100), which writes the PDFs and the books.
def on_post_build(*, config: MkDocsConfig) -> None:
    """Deletes the PDFs of the pages."""

    for path in _page_pdfs:
        if os.path.isfile(path):
            os.remove(path)
