"""Official Python client for the Esky Studio public API (eskystudio.space).

Dependency-free: talks to the documented REST API over urllib only.

    from eskystudio import Client

    api = Client()
    api.overview()                       # studio overview
    api.page("/about")                   # page reference
    api.search_blog("agent readiness")   # blog search
    api.case_studies()                   # list case studies
    api.company()                        # structured company info
    api.health()                         # health check

Docs: https://eskystudio.space/developers
Spec: https://eskystudio.space/openapi.json
"""

from .client import Client, EskystudioError, API_VERSION, DEFAULT_BASE_URL

__all__ = ["Client", "EskystudioError", "API_VERSION", "DEFAULT_BASE_URL"]
__version__ = "1.0.0"
