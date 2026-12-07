package eskystudio

// Response types mirroring the OpenAPI schemas (https://eskystudio.space/openapi.json).

// StudioOverview is the /studio/overview response.
type StudioOverview struct {
	Studio       string        `json:"studio"`
	Tagline      string        `json:"tagline"`
	Location     string        `json:"location"`
	Services     []string      `json:"services"`
	SelectedWork []SelectedWork `json:"selectedWork"`
	Contact      string        `json:"contact"`
	Founder      string        `json:"founder"`
	Links        Links         `json:"links"`
}

// SelectedWork is one item of a studio overview's selected work.
type SelectedWork struct {
	Name string `json:"name"`
	Type string `json:"type"`
	URL  string `json:"url"`
}

// Links are the studio's public profile links.
type Links struct {
	GitHub     string `json:"github"`
	X          string `json:"x"`
	ReleaseBar string `json:"releaseBar"`
}

// PageReference is the /pages response.
type PageReference struct {
	Path        string `json:"path"`
	MarkdownURL string `json:"markdownUrl"`
	HTMLURL     string `json:"htmlUrl"`
	Note        string `json:"note"`
}

// BlogSearchResults is the /blog/search response.
type BlogSearchResults struct {
	Query   string       `json:"query"`
	Results []BlogResult `json:"results"`
	Note    string       `json:"note,omitempty"`
}

// BlogResult is one blog search hit.
type BlogResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
}

// CaseStudiesList is the /work/case-studies response (cursor-paginated).
type CaseStudiesList struct {
	Data       []CaseStudy `json:"data"`
	Pagination Pagination  `json:"pagination"`
}

// CaseStudy is one case study entry.
type CaseStudy struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Detail string `json:"detail"`
	URL    string `json:"url"`
}

// Pagination is the cursor-pagination envelope.
type Pagination struct {
	HasMore    bool    `json:"has_more"`
	NextCursor *string `json:"next_cursor"`
	Count      int     `json:"count"`
}

// CompanyInfo is the /company response.
type CompanyInfo struct {
	Name          string          `json:"name"`
	LegalName     string          `json:"legalName"`
	TradingAs     string          `json:"tradingAs"`
	Founder       string          `json:"founder"`
	Jurisdiction  string          `json:"jurisdiction"`
	Address       CompanyAddress  `json:"address"`
	Contact       CompanyContact  `json:"contact"`
	VATRegistered bool            `json:"vatRegistered"`
	Services      []string        `json:"services"`
	Founded       string          `json:"founded"`
	Links         CompanyLinks    `json:"links"`
}

// CompanyAddress is a company's postal locality.
type CompanyAddress struct {
	Locality string `json:"locality"`
	Country  string `json:"country"`
}

// CompanyContact is a company's contact details.
type CompanyContact struct {
	Email string `json:"email"`
	URL   string `json:"url"`
}

// CompanyLinks are a company's public links.
type CompanyLinks struct {
	Website    string `json:"website"`
	GitHub     string `json:"github"`
	X          string `json:"x"`
	ReleaseBar string `json:"releaseBar"`
}

// HealthResponse is the /health response.
type HealthResponse struct {
	OK        bool   `json:"ok"`
	App       string `json:"app"`
	Database  string `json:"database"`
	MS        int    `json:"ms"`
	CheckedAt string `json:"checkedAt,omitempty"`
}
