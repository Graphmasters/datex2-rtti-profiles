"""MkDocs hook of the bundled scripts (hooks in mkdocs.yml).

MkDocs does not notice when a file of extra_javascript is missing: the site would be built without
diagrams and highlighted code.
"""

from __future__ import annotations

from pathlib import Path

from mkdocs.config.defaults import MkDocsConfig
from mkdocs.exceptions import PluginError


def on_pre_build(*, config: MkDocsConfig) -> None:
    """Fails the build when Vite has not written the scripts yet."""

    for name in ("site.js", "site.css"):
        if not (Path(config.docs_dir) / "assets" / "web" / name).is_file():
            raise PluginError(
                f"docs/assets/web/{name} is missing. Run: "
                "npm ci --ignore-scripts --prefix docs/web && npm run build --prefix docs/web"
            )
