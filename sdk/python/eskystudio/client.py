"""Esky Studio API client — dependency-free (stdlib urllib only)."""

from __future__ import annotations

import json
import urllib.error
import urllib.parse
import urllib.request
from typing import Any

DEFAULT_BASE_URL = "https://eskystudio.space/api"
API_VERSION = "v1"


class EskystudioError(Exception):
    """Raised when the API returns a non-2xx response (RFC 9457 problem)."""

    def __init__(self, status: int, problem: dict[str, Any] | str):
        if isinstance(problem, dict):
            detail = problem.get("detail") or problem.get("title") or f"HTTP {status}"
            self.hint = problem.get("hint")
        else:
            detail = str(problem)
            self.hint = None
        self.status = status
        self.problem = problem
        super().__init__(f"{detail} (status {status})")


class Client:
    """Minimal synchronous client for the public read-only API.

    Args:
        base_url: override the API base (default https://eskystudio.space/api).
        timeout: per-request timeout in seconds.
    """

    def __init__(self, base_url: str = DEFAULT_BASE_URL, timeout: float = 30.0) -> None:
        self.base_url = base_url.rstrip("/")
        self.timeout = timeout

    def _get(self, path: str, params: dict[str, Any] | None = None) -> Any:
        url = f"{self.base_url}{path}"
        if params:
            clean = {k: v for k, v in params.items() if v is not None and v != ""}
            if clean:
                url += "?" + urllib.parse.urlencode(clean)
        request = urllib.request.Request(url, headers={"accept": "application/json"})
        try:
            with urllib.request.urlopen(request, timeout=self.timeout) as response:
                return json.loads(response.read().decode("utf-8"))
        except urllib.error.HTTPError as exc:
            body: Any
            try:
                body = json.loads(exc.read().decode("utf-8"))
            except Exception:
                body = exc.reason
            raise EskystudioError(exc.code, body) from None

    # -- documented operations ------------------------------------------------

    def overview(self, fields: list[str] | None = None) -> dict[str, Any]:
        """GET /studio/overview — high-level studio information."""
        return self._get("/studio/overview", {"fields": ",".join(fields)} if fields else None)

    def page(self, path: str) -> dict[str, Any]:
        """GET /pages — markdown + HTML URLs for a page path."""
        return self._get("/pages", {"path": path})

    def search_blog(self, query: str, limit: int = 5) -> dict[str, Any]:
        """GET /blog/search — search blog posts by keyword."""
        return self._get("/blog/search", {"query": query, "limit": limit})

    def case_studies(self, cursor: str | None = None, limit: int = 20) -> dict[str, Any]:
        """GET /work/case-studies — cursor-paginated case studies."""
        return self._get("/work/case-studies", {"cursor": cursor, "limit": limit})

    def company(self) -> dict[str, Any]:
        """GET /company — structured company information."""
        return self._get("/company")

    def health(self, detail: str = "summary") -> dict[str, Any]:
        """GET /health — health check."""
        return self._get("/health", {"detail": detail})
