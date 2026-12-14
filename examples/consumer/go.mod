// A second app built on AssessGap's core alone, as its own module: it can
// import github.com/assessgap/assessgap/core/... and nothing under internal/
// (docs/dev/core-package.md). The replace builds it against this checkout.
module example.com/assessgap-consumer

go 1.26.5

require github.com/assessgap/assessgap v0.0.0-00010101000000-000000000000

require (
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	golang.org/x/sys v0.50.0 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
	modernc.org/sqlite v1.63.0 // indirect
)

replace github.com/assessgap/assessgap => ../..
