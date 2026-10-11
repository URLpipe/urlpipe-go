package urlpipe

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Metadata is the result of [Client.Meta]: everything the page declares about
// itself, with the same fields for every page. A value the page does not
// declare is empty — "" for a string, nil for Image and Video, an empty slice
// for a list. URLs are absolute; dates are ISO 8601, as given.
type Metadata struct {
	// FinalURL is where the page ended up, after its redirects; the page's
	// relative URLs are resolved against it.
	FinalURL     string `json:"final_url"`
	CanonicalURL string `json:"canonical_url"`
	// Title is the page's own title, without the site's name around it.
	Title       string `json:"title"`
	Description string `json:"description"`
	SiteName    string `json:"site_name"`
	// Type is the kind of page the page declares: "article", "website",
	// "product", "video", "profile", "recipe" and so on.
	Type string `json:"type"`
	// Language is an ISO 639-1 code such as "en".
	Language string `json:"language"`
	// Locale is the most specific tag declared for that language, e.g. "en-US".
	Locale      string           `json:"locale"`
	Authors     []MetadataAuthor `json:"authors"`
	PublishedAt string           `json:"published_at"`
	ModifiedAt  string           `json:"modified_at"`
	Image       *MetadataImage   `json:"image"`
	Video       *MetadataVideo   `json:"video"`
	FaviconURL  string           `json:"favicon_url"`
	Icons       []MetadataIcon   `json:"icons"`
	LogoURL     string           `json:"logo_url"`
	Feeds       []MetadataFeed   `json:"feeds"`
	Keywords    []string         `json:"keywords"`
	ThemeColor  string           `json:"theme_color"`
	Generator   string           `json:"generator"`
	ManifestURL string           `json:"manifest_url"`
	Robots      MetadataRobots   `json:"robots"`
	// OpenGraph and Twitter are the page's og: and twitter: tags as declared.
	OpenGraph           MetadataOpenGraph   `json:"open_graph"`
	Twitter             MetadataTwitter     `json:"twitter"`
	Alternates          []MetadataAlternate `json:"alternates"`
	OEmbedURL           string              `json:"oembed_url"`
	StructuredDataTypes []string            `json:"structured_data_types"`
}

// MetadataAuthor is one author of the page.
type MetadataAuthor struct {
	Name     string   `json:"name"`
	URL      string   `json:"url"`
	Profiles []string `json:"profiles"`
}

// MetadataImage is the page's share image, with what the page declares about
// it. Width and Height are 0 when the page does not declare them.
type MetadataImage struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Alt    string `json:"alt"`
	Type   string `json:"type"`
}

// MetadataVideo is the page's video.
type MetadataVideo struct {
	URL    string `json:"url"`
	Type   string `json:"type"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// MetadataIcon is an icon the page declares.
type MetadataIcon struct {
	URL   string `json:"url"`
	Rel   string `json:"rel"`
	Sizes string `json:"sizes"`
	Type  string `json:"type"`
}

// MetadataFeed is an RSS, Atom or JSON feed.
type MetadataFeed struct {
	URL   string `json:"url"`
	Type  string `json:"type"`
	Title string `json:"title"`
}

// MetadataRobots says whether search engines may index the page and follow
// its links.
type MetadataRobots struct {
	Index  bool `json:"index"`
	Follow bool `json:"follow"`
}

// MetadataOpenGraph holds the page's og: tags as declared.
type MetadataOpenGraph struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image"`
	URL         string `json:"url"`
	Type        string `json:"type"`
	SiteName    string `json:"site_name"`
	Locale      string `json:"locale"`
}

// MetadataTwitter holds the page's twitter: tags as declared.
type MetadataTwitter struct {
	Card        string `json:"card"`
	Site        string `json:"site"`
	Creator     string `json:"creator"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image"`
}

// MetadataAlternate is the page in another language.
type MetadataAlternate struct {
	Hreflang string `json:"hreflang"`
	URL      string `json:"url"`
}

// Console message types.
const (
	ConsoleError     = "error"
	ConsoleWarning   = "warning"
	ConsoleException = "exception"
)

// ConsoleEntry is one message from [Client.Console].
type ConsoleEntry struct {
	// Type is "error", "warning" or "exception".
	Type string `json:"type"`
	Text string `json:"text"`
}

// Technologies is the result of [Client.Technologies].
type Technologies struct {
	// FinalURL is where the page ended up, after its redirects.
	FinalURL string `json:"final_url"`
	// Technologies is every technology detected, most certain first.
	Technologies []Technology `json:"technologies"`
}

// Technology is one technology a page is built with.
type Technology struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
	// Version is empty when the page does not give it away.
	Version string `json:"version"`
	// Confidence is how sure the detection is, 0 to 100.
	Confidence  int                  `json:"confidence"`
	Categories  []TechnologyCategory `json:"categories"`
	Website     string               `json:"website"`
	Description string               `json:"description"`
	CPE         string               `json:"cpe"`
	// DetectedBy names the signals that gave it away: "headers", "cookies",
	// "js", "meta" and so on. Empty for a technology that is only implied.
	DetectedBy []string `json:"detected_by"`
	// ImpliedBy names the detected technologies that imply this one.
	ImpliedBy []string `json:"implied_by"`
}

// TechnologyCategory is a kind of technology, such as {"cms", "CMS"}.
type TechnologyCategory struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// Screenshot is the decoded image from [Client.Screenshot].
type Screenshot struct {
	// Data is the image itself.
	Data []byte
	// MIMEType is image/png, image/jpeg or image/webp, read off the bytes.
	MIMEType string
	// ResultURL is a link to the image that needs no API key, valid for the
	// 30 days the result is kept. Empty when the response carried none.
	ResultURL string
}

// Save writes the image to path.
func (s *Screenshot) Save(path string) error {
	return os.WriteFile(path, s.Data, 0o644)
}

// decodeBase64 reads a Base64 body, padded or not, whatever whitespace it
// was wrapped with.
func decodeBase64(b64, what string) ([]byte, error) {
	b64 = strings.Map(func(r rune) rune {
		switch r {
		case '\n', '\r', ' ', '\t':
			return -1
		}
		return r
	}, b64)
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		data, err = base64.RawStdEncoding.DecodeString(b64)
		if err != nil {
			return nil, fmt.Errorf("urlpipe: decoding the %s's Base64: %w", what, err)
		}
	}
	return data, nil
}

func decodeScreenshot(b64 string, resultURL string) (*Screenshot, error) {
	data, err := decodeBase64(b64, "screenshot")
	if err != nil {
		return nil, err
	}
	return &Screenshot{Data: data, MIMEType: detectMIME(data), ResultURL: resultURL}, nil
}

// PDF is the decoded file from [Client.PDF].
type PDF struct {
	// Data is the PDF itself.
	Data []byte
	// MIMEType is application/pdf.
	MIMEType string
	// ResultURL is a link to the PDF that needs no API key, valid for the
	// 30 days the result is kept. Empty when the response carried none.
	ResultURL string
}

// Save writes the PDF to path.
func (p *PDF) Save(path string) error {
	return os.WriteFile(path, p.Data, 0o644)
}

func decodePDF(b64 string, resultURL string) (*PDF, error) {
	data, err := decodeBase64(b64, "PDF")
	if err != nil {
		return nil, err
	}
	return &PDF{Data: data, MIMEType: "application/pdf", ResultURL: resultURL}, nil
}

// Extraction is the result of [Client.Extract]: one value per requested
// field.
type Extraction struct {
	// Values holds each field's value under its name: a string, float64,
	// bool, map[string]any or []any, or nil where the page gives no value.
	Values map[string]any
	// Keys lists the fields in the order they were asked for.
	Keys []string
	// Raw is the result exactly as the API sent it.
	Raw json.RawMessage
}

// Decode reads the extraction into v, as [json.Unmarshal] would: a pointer
// to a struct whose json tags are the field names.
func (x *Extraction) Decode(v any) error {
	return json.Unmarshal(x.Raw, v)
}

// MarshalJSON writes the extraction as the API sent it, keys in order.
func (x *Extraction) MarshalJSON() ([]byte, error) {
	if len(x.Raw) == 0 {
		return []byte("null"), nil
	}
	return x.Raw, nil
}

// UnmarshalJSON decodes the object and records its keys' order.
func (x *Extraction) UnmarshalJSON(b []byte) error {
	*x = Extraction{Raw: append(json.RawMessage(nil), b...)}
	if err := json.Unmarshal(b, &x.Values); err != nil {
		return err
	}
	keys, err := objectKeys(b)
	x.Keys = keys
	return err
}

// objectKeys lists a JSON object's keys in the order they appear.
func objectKeys(b []byte) ([]string, error) {
	var keys []string
	dec := json.NewDecoder(bytes.NewReader(b))
	if _, err := dec.Token(); err != nil { // {
		return nil, err
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return nil, err
		}
		if k, ok := key.(string); ok {
			keys = append(keys, k)
		}
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return nil, err
		}
	}
	return keys, nil
}

func detectMIME(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case bytes.HasPrefix(b, []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg"
	case len(b) >= 12 && string(b[0:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return "image/webp"
	}
	return "image/png"
}

// Lighthouse is the result of [Client.Lighthouse]. The documented fields are
// decoded; Raw holds the whole JSON object for anything else.
type Lighthouse struct {
	URL       string `json:"url"`
	FetchTime string `json:"fetchTime"`
	Device    string `json:"device"`
	// Categories has performance, accessibility, best-practices and seo.
	// A category Lighthouse no longer reports (pwa) is nil.
	Categories map[string]*LighthouseCategory `json:"categories"`
	// Metrics has first-contentful-paint, largest-contentful-paint,
	// cumulative-layout-shift, total-blocking-time and the rest. A metric
	// Lighthouse could not compute is nil.
	Metrics map[string]*LighthouseMetric `json:"metrics"`
	// Audits is only present with IncludeAudits.
	Audits map[string]json.RawMessage `json:"audits"`
	// Raw is the result exactly as the API sent it.
	Raw json.RawMessage `json:"-"`
}

// LighthouseCategory is one category score, from 0 to 1.
type LighthouseCategory struct {
	Score *float64 `json:"score"`
	Title string   `json:"title"`
}

// LighthouseMetric is one measured metric.
type LighthouseMetric struct {
	Score        *float64 `json:"score"`
	DisplayValue string   `json:"displayValue"`
	NumericValue *float64 `json:"numericValue"`
	NumericUnit  string   `json:"numericUnit"`
}

// UnmarshalJSON decodes the documented fields and keeps the raw object.
func (l *Lighthouse) UnmarshalJSON(b []byte) error {
	type plain Lighthouse
	var p plain
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	*l = Lighthouse(p)
	l.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// ScrapeResult is the result of [Client.Scrape]: one entry per requested
// operation. Use the typed accessors (Markdown, Meta, Screenshot, PDF, ...) to
// read an operation's result.
type ScrapeResult struct {
	URL string `json:"url"`
	// FinalURL is where the page ended up, after its redirects.
	FinalURL   string                        `json:"final_url"`
	Operations map[Operation]ScrapeOperation `json:"operations"`
	// Order lists the operations in the order the API returned them, which
	// is the order they were asked for.
	Order []Operation `json:"-"`
}

// UnmarshalJSON decodes the scrape object and records the operations' order.
func (s *ScrapeResult) UnmarshalJSON(b []byte) error {
	var aux struct {
		URL        string          `json:"url"`
		FinalURL   string          `json:"final_url"`
		Operations json.RawMessage `json:"operations"`
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	*s = ScrapeResult{URL: aux.URL, FinalURL: aux.FinalURL}
	if len(aux.Operations) == 0 || string(aux.Operations) == "null" {
		return nil
	}
	if err := json.Unmarshal(aux.Operations, &s.Operations); err != nil {
		return err
	}
	keys, err := objectKeys(aux.Operations)
	for _, k := range keys {
		s.Order = append(s.Order, Operation(k))
	}
	return err
}

// ScrapeOperation is one operation's outcome inside a scrape.
type ScrapeOperation struct {
	Success bool `json:"success"`
	// Result is the operation's result in its usual format, as JSON.
	Result json.RawMessage `json:"result"`
	// Error is the failure message when Success is false.
	Error string `json:"error"`
	// Cached is true when the operation was served from cache (free).
	Cached bool `json:"cached"`
}

// OperationError is returned by the [ScrapeResult] accessors when that
// operation failed, is still running, or was not requested.
type OperationError struct {
	Operation Operation
	Message   string
}

func (e *OperationError) Error() string {
	return fmt.Sprintf("urlpipe: scrape operation %s: %s", e.Operation, e.Message)
}

// Pending reports whether the operation (a lighthouse audit) was still
// running when the scrape answered. Fetch the scrape again with
// [Client.Result] and its token to pick it up.
func (e *OperationError) Pending() bool { return e.Message == "processing_timeout" }

func (s *ScrapeResult) result(op Operation) (any, error) {
	entry, ok := s.Operations[op]
	if !ok {
		return nil, &OperationError{Operation: op, Message: "not requested"}
	}
	if !entry.Success {
		msg := entry.Error
		if msg == "" {
			msg = "failed"
		}
		return nil, &OperationError{Operation: op, Message: msg}
	}
	return decodeJSONResult(op, entry.Result, "")
}

func scrapeGet[T any](s *ScrapeResult, op Operation) (T, error) {
	var zero T
	v, err := s.result(op)
	if err != nil {
		return zero, err
	}
	t, _ := v.(T)
	return t, nil
}

// Markdown is the markdown operation's result.
func (s *ScrapeResult) Markdown() (string, error) { return scrapeGet[string](s, OperationMarkdown) }

// HTML is the html operation's result.
func (s *ScrapeResult) HTML() (string, error) { return scrapeGet[string](s, OperationHTML) }

// Summary is the summarize operation's result.
func (s *ScrapeResult) Summary() (string, error) { return scrapeGet[string](s, OperationSummarize) }

// Screenshot is the screenshot operation's image, decoded.
func (s *ScrapeResult) Screenshot() (*Screenshot, error) {
	return scrapeGet[*Screenshot](s, OperationScreenshot)
}

// PDF is the pdf operation's file, decoded.
func (s *ScrapeResult) PDF() (*PDF, error) { return scrapeGet[*PDF](s, OperationPDF) }

// Extract is the extract operation's result.
func (s *ScrapeResult) Extract() (*Extraction, error) {
	return scrapeGet[*Extraction](s, OperationExtract)
}

// Meta is the meta operation's result.
func (s *ScrapeResult) Meta() (*Metadata, error) { return scrapeGet[*Metadata](s, OperationMeta) }

// Keywords is the keywords operation's result.
func (s *ScrapeResult) Keywords() ([]string, error) {
	return scrapeGet[[]string](s, OperationKeywords)
}

// Console is the console operation's result.
func (s *ScrapeResult) Console() ([]ConsoleEntry, error) {
	return scrapeGet[[]ConsoleEntry](s, OperationConsole)
}

// Technologies is the technologies operation's result.
func (s *ScrapeResult) Technologies() (*Technologies, error) {
	return scrapeGet[*Technologies](s, OperationTechnologies)
}

// Lighthouse is the lighthouse operation's result.
func (s *ScrapeResult) Lighthouse() (*Lighthouse, error) {
	return scrapeGet[*Lighthouse](s, OperationLighthouse)
}

// isText reports whether op answers in text/plain.
func isText(op Operation) bool {
	switch op {
	case OperationMarkdown, OperationHTML, OperationSummarize, OperationScreenshot, OperationPDF:
		return true
	}
	return false
}

// decodeBody turns a 200 body into the operation's typed result. With no
// operation hint, JSON parses as JSON and anything else stays a string.
func decodeBody(op Operation, body []byte, contentType, resultURL string) (any, error) {
	switch {
	case op == "":
		if strings.Contains(contentType, "json") {
			var v any
			if err := json.Unmarshal(body, &v); err != nil {
				return nil, fmt.Errorf("urlpipe: decoding the result: %w", err)
			}
			return v, nil
		}
		return string(body), nil
	case op == OperationScreenshot:
		return decodeScreenshot(string(body), resultURL)
	case op == OperationPDF:
		return decodePDF(string(body), resultURL)
	case isText(op):
		return string(body), nil
	}
	return decodeJSONResult(op, body, resultURL)
}

// decodeJSONResult types a result that arrives as a JSON value: a scrape
// entry, a webhook's result, or the body of a JSON operation.
func decodeJSONResult(op Operation, raw json.RawMessage, resultURL string) (any, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	if isText(op) {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("urlpipe: decoding the %s result: %w", op, err)
		}
		if op == OperationScreenshot {
			return decodeScreenshot(s, resultURL)
		}
		if op == OperationPDF {
			return decodePDF(s, resultURL)
		}
		return s, nil
	}
	var (
		v   any
		err error
	)
	switch op {
	case OperationMeta:
		v, err = decodeInto[*Metadata](raw)
	case OperationKeywords:
		v, err = decodeInto[[]string](raw)
	case OperationExtract:
		v, err = decodeInto[*Extraction](raw)
	case OperationConsole:
		v, err = decodeInto[[]ConsoleEntry](raw)
	case OperationTechnologies:
		v, err = decodeInto[*Technologies](raw)
	case OperationLighthouse:
		v, err = decodeInto[*Lighthouse](raw)
	case OperationScrape:
		v, err = decodeInto[*ScrapeResult](raw)
	default:
		v, err = decodeInto[any](raw)
	}
	if err != nil {
		return nil, fmt.Errorf("urlpipe: decoding the %s result: %w", op, err)
	}
	return v, nil
}

func decodeInto[T any](raw []byte) (T, error) {
	var v T
	err := json.Unmarshal(raw, &v)
	return v, err
}
