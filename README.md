<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/inkmonkey-wordmark-dark.png">
    <img src="docs/brand/inkmonkey-wordmark.png" alt="inkmonkey" width="480">
  </picture>
</p>
<p align="center">
  <img src="docs/brand/inkmonkey-mascot.png" alt="The inkmonkey mascot: a cartoon monkey splashing ink on a PDF page" width="240">
</p>

# inkmonkey

## Attribution

**inkmonkey is a fork of [go-pdf/fpdf](https://codeberg.org/go-pdf/fpdf).**
go-pdf/fpdf continues [jung-kurt/gofpdf](https://github.com/jung-kurt/gofpdf)
by Kurt Jung, which in turn is a Go port of Olivier Plathey's
[FPDF](http://www.fpdf.org/) for PHP.

The original authors and copyright holders, as named in [LICENSE](LICENSE):

- The Go-PDF authors (go-pdf/fpdf), copyright 2021
- David Barnes, copyright 2020
- Kurt Jung and the contributors acknowledged in the documentation
  (jung-kurt/gofpdf), copyright 2017

inkmonkey is used under the [MIT licence](LICENSE), and credit for nearly all
of its code goes to them. LICENSE and every copyright notice in the source are
kept exactly as upstream has them. The full upstream acknowledgments are
reproduced [below](#upstream-acknowledgments).

inkmonkey is **not affiliated with or endorsed by** go-pdf/fpdf,
jung-kurt/gofpdf, FPDF, or any of their authors. Please do not report
inkmonkey problems to those projects.

The inkmonkey name, logo, wordmark and mascot artwork in
[`docs/brand/`](docs/brand/) are **not** covered by the MIT licence. They are
© 2026 Sean Mathews - monkeysfoot, all rights reserved; see
[docs/brand/README.md](docs/brand/README.md).

## What inkmonkey is

A Go library for generating PDF documents: text, drawing, images, fonts
(including UTF-8 TrueType), templates, layers, links, attachments, barcodes
and the rest of go-pdf/fpdf's feature set. The API is upstream's, unchanged;
only the module path and package name differ.

It is based on go-pdf/fpdf **v0.12.0**.

``` shell
go get github.com/monkeysfoot/inkmonkey
```

``` go
import "github.com/monkeysfoot/inkmonkey"

pdf := inkmonkey.New("P", "mm", "A4", "")
pdf.AddPage()
pdf.SetFont("Arial", "B", 16)
pdf.Cell(40, 10, "Hello, world")
err := pdf.OutputFileAndClose("hello.pdf")
```

Code written against go-pdf/fpdf can switch by importing
`fpdf "github.com/monkeysfoot/inkmonkey"`, which keeps every `fpdf.` call site
as it is. The package documentation, the examples in `fpdf_example_test.go`
and upstream's [README at v0.12.0](https://codeberg.org/go-pdf/fpdf/src/tag/v0.12.0/README.md)
all apply.

## Why it exists

- **Determinism.** The projects built on inkmonkey need byte-identical PDFs from
  identical input, so renders can be compared against golden files and
  reproduced later. Upstream's `SetCatalogSort` aims at this but has gaps;
  inkmonkey fixes them and tests for them.
- **Contribution policy.** Upstream does not accept AI-assisted
  contributions. inkmonkey's maintenance is AI-assisted, so its fixes live
  here rather than being offered upstream.

### Determinism guarantees

Given the same inputs, the same Go toolchain version, and a document set up
with `SetCatalogSort(true)`, `SetCreationDate` and `SetModificationDate`,
inkmonkey writes the same bytes on every run. Fixes are made test-first:
each one starts with a test that renders a document repeatedly and requires
identical output.

The guarantee does not yet cover these, which still write in Go map
iteration order regardless of `SetCatalogSort`:

- spot colours (`AddSpotColor`), when a document has more than one;
- page boxes (`SetPageBox`), when a page has more than one;
- objects and templates imported through `contrib/gofpdi`;
- alias replacement (`RegisterAlias`), when one alias overlaps another.

Compressed streams come from Go's `compress/flate`, so output can change
between Go releases. The reference PDFs under `pdf/reference` match the Go
version in `go.mod`, which is the version CI uses.

## Changes from upstream

- Module path `github.com/monkeysfoot/inkmonkey`, root package `inkmonkey`
  (mechanical rename; importers inside the repo alias it as `fpdf`).
- With `SetCatalogSort(true)`, images of equal pixel width are written in a
  total order (width, then key) instead of random order. Images and fonts
  that share a content hash are likewise ordered by key in the resource
  dictionaries, and a template's images follow the document's own
  `SetCatalogSort` setting rather than the package default.
- This README and a GitHub Actions workflow running `go test ./...` on Linux
  and Windows.

## Pulling upstream fixes

The `upstream` remote points at https://codeberg.org/go-pdf/fpdf. Upstream
uses the same `vX.Y.Z` tag names as inkmonkey, so its tags are fetched into
their own `upstream/` namespace:

``` shell
git remote add upstream https://codeberg.org/go-pdf/fpdf
git config remote.upstream.tagOpt --no-tags
git config --add remote.upstream.fetch '+refs/tags/*:refs/tags/upstream/*'
```

Upstream releases are merged by tag, never rebased:

``` shell
git fetch upstream
git merge upstream/v0.13.0   # the upstream tag being adopted
go test ./...
```

Upstream changes are published as the next inkmonkey version, below.

inkmonkey's own changes stay small, separate commits on top, so each merge
touches as little as possible. When upstream changes this README, keep
inkmonkey's. If upstream fixes something inkmonkey already fixed, take
upstream's version and drop inkmonkey's.

## Releasing

inkmonkey versions are annotated `vX.Y.Z` tags on `main`. While inkmonkey is
`v0.x`, a fix bumps the patch and a feature, behaviour change or adopted
upstream release bumps the minor. Record the upstream base in the tag message.

``` shell
git switch main && git pull
go vet ./... && go test ./...
git tag -a v0.2.0 -m "v0.2.0: <what changed>; upstream base v0.12.0"
git push origin v0.2.0
```

- **Push one tag by name, never `git push --tags`** (or `--mirror`). The clone
  holds upstream's tags as `upstream/vX.Y.Z`, and `--tags` would publish them.
- **A published tag is permanent.** Once anyone fetches a version, the Go
  module proxy and checksum database keep that exact commit forever. Never
  move or delete a tag; release the next version instead, and retract a bad
  one with a `retract` directive in `go.mod`.

### Guards

Set up every clone with:

``` shell
git config core.hooksPath .githooks
git remote set-url --push upstream DISABLED
```

[`.githooks/pre-push`](.githooks/pre-push) refuses any tag that isn't a
`vX.Y.Z` release name (so `--tags` fails on the `upstream/` tags), a
lightweight release tag, moving or deleting a tag the remote already has, and
any push to go-pdf/fpdf. The `DISABLED` push URL stops a push to upstream
before it starts. On GitHub, a tag ruleset blocks updating or deleting `v*`
tags and creating `upstream/*` tags, for clones without the hook.

## License

MIT, as upstream. See [LICENSE](LICENSE).

### Upstream acknowledgments

Thank you to Kurt Jung who originally wrote [gofpdf](https://github.com/jung-kurt/gofpdf) in 2013 - 2019.
This package’s code and documentation are closely derived from the
[FPDF](http://www.fpdf.org/) library created by Olivier Plathey, and a
number of font and image resources are copied directly from it. Bruno
Michel has provided valuable assistance with the code. Drawing support
is adapted from the FPDF geometric figures script by David Hernández
Sanz. Transparency support is adapted from the FPDF transparency script
by Martin Hall-May. Support for gradients and clipping is adapted from
FPDF scripts by Andreas Würmser. Support for outline bookmarks is
adapted from Olivier Plathey by Manuel Cornes. Layer support is adapted
from Olivier Plathey. Support for transformations is adapted from the
FPDF transformation script by Moritz Wagner and Andreas Würmser. PDF
protection is adapted from the work of Klemen Vodopivec for the FPDF
product. Lawrence Kesteloot provided code to allow an image’s extent to
be determined prior to placement. Support for vertical alignment within
a cell was provided by Stefan Schroeder. Ivan Daniluk generalized the
font and image loading code to use the Reader interface while
maintaining backward compatibility. Anthony Starks provided code for the
Polygon function. Robert Lillack provided the Beziergon function and
corrected some naming issues with the internal curve function. Claudio
Felber provided implementations for dashed line drawing and generalized
font loading. Stani Michiels provided support for multi-segment path
drawing with smooth line joins, line join styles, enhanced fill modes,
and has helped greatly with package presentation and tests. Templating
is adapted by Marcus Downing from the FPDF\_Tpl library created by Jan
Slabon and Setasign. Jelmer Snoeck contributed packages that generate a
variety of barcodes and help with registering images on the web. Jelmer
Snoek and Guillermo Pascual augmented the basic HTML functionality with
aligned text. Kent Quirk implemented backwards-compatible support for
reading DPI from images that support it, and for setting DPI manually
and then having it properly taken into account when calculating image
size. Paulo Coutinho provided support for static embedded fonts. Dan
Meyers added support for embedded JavaScript. David Fish added a generic
alias-replacement function to enable, among other things, table of
contents functionality. Andy Bakun identified and corrected a problem in
which the internal catalogs were not sorted stably. Paul Montag added
encoding and decoding functionality for templates, including images that
are embedded in templates; this allows templates to be stored
independently of gofpdf. Paul also added support for page boxes used in
printing PDF documents. Wojciech Matusiak added supported for word
spacing. Artem Korotkiy added support of UTF-8 fonts. Dave Barnes added
support for imported objects and templates. Brigham Thompson added
support for rounded rectangles. Joe Westcott added underline
functionality and optimized image storage. Benoit KUGLER contributed
support for rectangles with corners of unequal radius, modification
times, and for file attachments and annotations.
