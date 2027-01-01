# Changelog

## 0.3.3 - 2027-01-01

- The Homebrew cask clears the macOS quarantine flag through Homebrew's install steps, so `brew` prints no deprecation warning about it. The library and the CLI are the same as in 0.3.2.

## 0.3.2 - 2026-10-21

- `QuotaExceededError` and `ConcurrencyLimitError` carry `NextPlan`, the plan above the account's current one (`Name`, `MonthlyPriceCents`, `MonthlyCredits`, `MaxConcurrentRequests`), and `UpgradeURL`, the page to move to it. On the highest plan `NextPlan` is nil and `UpgradeURL` empty.

## 0.3.1 - 2026-10-12

- `--scroll-to-bottom` on every analysis command scrolls the page before it is read, for as long as scrolling loads more: the whole of a listing or a feed that loads as a visitor scrolls. In the library it is `PageOptions: map[string]any{"scroll_to_bottom": true}`.

## 0.3.0 - 2026-10-12

- `Client.PDF` returns the whole rendered page as a PDF (`POST /pdf`): a `*PDF` with the decoded `Data`, `MIMEType`, `ResultURL` and `Save`. `PDFOptions.PDF` chooses the paper, orientation, margins, scale, backgrounds, the print or screen stylesheet and `single_page`.
- `Client.Extract` returns data from a page in a schema you define (`POST /extract`): pass `[]Field` and get an `*Extraction` with exactly those keys, in order — `Values`, `Keys`, `Raw`, and `Decode` to read it into a struct. `ExtractOptions.Instructions` adds guidance in plain words.
- `OperationPDF` and `OperationExtract` are operations of a scrape: `ScrapeOptions` takes `PDF`, `Fields` and `Instructions`, and `ScrapeResult.PDF` and `ScrapeResult.Extract` read the results.
- `urlpipe pdf <url>` saves the PDF, with `--paper`, `--landscape`, `--margin`, `--scale`, `--no-background`, `--media` and `--single-page`.
- `urlpipe extract <url>` writes the data as JSON, its fields named with `--field NAME:TYPE[:DESCRIPTION]` or a JSON file given to `--fields`; `urlpipe scrape` takes the same flags for its extract operation.
- `--block-popups` on every analysis command removes newsletter, app-install and promotional popups before the page is read.
- `Client.Technologies` detects what a page is built with (`POST /technologies`): its CMS, frameworks, analytics, CDN and web server, each with its version, a confidence and the signals it was detected by. `Technologies`, `Technology` and `TechnologyCategory` describe the result, `OperationTechnologies` is an operation of a scrape, and `ScrapeResult.Technologies` reads it there.
- `urlpipe technologies <url>` writes them one per line, or the whole result with `--json`.
- `Meta.FinalURL` is the address the page ended on, after its redirects (the `X-Final-Url` header). `Metadata`, `ScrapeResult` and `WebhookEvent` carry it as `FinalURL` too.
- `Metadata` carries the fixed shape of `/meta`: `CanonicalURL`, `Title`, `Description`, `SiteName`, `Type`, `Language`, `Locale`, `Authors`, `PublishedAt`, `ModifiedAt`, `Image`, `Video`, `FaviconURL`, `Icons`, `LogoURL`, `Feeds`, `Keywords`, `ThemeColor`, `Generator`, `ManifestURL`, `Robots`, `OpenGraph`, `Twitter`, `Alternates`, `OEmbedURL` and `StructuredDataTypes`, with a type for each nested object. `MainImageURL`, `AuthorName`, `PublicationDate`, `FeedURL` and `AdditionalAuthorInformation` are gone: read `Image.URL`, `Authors`, `PublishedAt` and `Feeds`.
- `urlpipe meta` describes the new fields, and costs 1 credit.

## 0.2.0 - 2026-09-27

- `urlpipe`, a command-line tool in `cmd/urlpipe`: every operation as a command (`markdown`, `html`, `summarize`, `screenshot`, `meta`, `keywords`, `console`, `lighthouse`, `scrape`, `result`), `login` to save the API key, and exit codes for CI (`console --fail-on-errors`, `lighthouse --min-score`). Released as binaries for macOS, Linux and Windows, in the Homebrew tap `urlpipe/tap` and the Scoop bucket `URLpipe/scoop-bucket`.
- `WithUserAgent` names the program making the requests; the User-Agent then reads `<product> urlpipe-go/<version>`.

## 0.1.0 - 2026-09-25

The first release.

- `NewClient` with functional options; the API key falls back to `URLPIPE_API_KEY`.
- One method per operation: `Markdown`, `HTML`, `Summarize`, `Screenshot`, `Meta`, `Keywords`, `Console`, `Lighthouse` and `Scrape`, returning a typed `Response[T]`, plus `Result` and `Wait` for tokens.
- Sync by default; an analysis that outlasts the 60-second sync window is polled for until it finishes.
- Response headers parsed into `Meta`: cache, processing time, credits and limits.
- Typed errors that work with `errors.Is` and `errors.As`.
- Automatic retries of transient failures, each carrying one `Idempotency-Key` per call.
- `VerifyWebhook` for signed webhook deliveries.
