# Nekretnine Fetcher

CLI tool written in Go that fetches the latest real estate ads from [Nekretnine.rs](https://www.nekretnine.rs) and displays them in a clean format.

## Features

- Fetches latest real estate ads from Nekretnine.rs listing page
- Extracts title, price, location, and link
- Lightweight and fast
- Uses HTML parsing with goquery

## Installation

```bash
git clone https://github.com/milossilnibot/nekretnine-fetcher.git
cd nekretnine-fetcher
go build -o nekretnine-fetcher
```

## Usage

```bash
./nekretnine-fetcher [pages]
```

- `pages` (optional): number of pages to fetch (default: 1)

Example output:
```
Fetching page 1
Found 10 ads on page 1

=== Total ads: 10 ===
1. Stan 45m², Novi Beograd
   Price: 450 €
   Location: Novi Beograd
   Link: https://www.nekretnine.rs/...
...
```

## Dependencies

- Go 1.24+
- github.com/PuerkitoBio/goquery

## License

MIT