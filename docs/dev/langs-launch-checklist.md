# Turning Spanish and Polish on, and off

The owner's and Claude's steps. Spanish and Polish are built, merged and **off**: `/es` and `/pl` (and everything under them) are the site's 404, no page links to them, the sitemap doesn't list them, and every English page is byte for byte what it was. Turning them on serves every page under `/es/…` and `/pl/…`, adds the language strip to every page (English too), lists both languages in the sitemap with `hreflang` alternates, and makes a signup's email links keep the language it was made in. English URLs never change and nothing redirects by browser language.

**The switch is one file on the server:** `/etc/assessgap/langs.env`, holding `ASSESSGAP_LANGS=es,pl` (`ops/deploy/langs.env.example`). Both units read it: `assessgap.service` (the pages) and `assessgap-mail.service` (email links), with `EnvironmentFile=-/etc/assessgap/langs.env`. Without the file, only English is served.

How the pages were translated: by AI, with every string checked by a second, independent AI review (the owner's decision, 2026-12-11; no human translator). Each translated page says so in its footer and links to the same page in English, which is the reference.

## 1. Deploy (languages still off)

1. Merge the stack (the maintainer: `gh stack merge`), then `ops/deploy/deploy.sh` as usual. It installs both units with the `langs.env` line, adds a `lang` column to the signups in `app.db` as the site starts (existing rows read as English; the schema version stays 2, so going back to the previous binary still works), and prints `langs: off (no /etc/assessgap/langs.env)`.
2. `scripts/smoke.sh https://assessgap.com` passes as before. With `SMOKE_LANGS` unset it detects that `/es` is a 404 and checks the languages are off (no `/es` or alternates in the sitemap).

Nothing a visitor sees changes.

## 2. Turn the languages on (the one step)

On the server (`ssh assessgap-web`):

```sh
echo 'ASSESSGAP_LANGS=es,pl' | sudo tee /etc/assessgap/langs.env && sudo systemctl restart assessgap
```

The mail timer reads the same file on its next hourly run. To turn on Spanish alone, write `ASSESSGAP_LANGS=es`.

## 3. Verify (Claude, from the MBP)

```sh
curl -sS https://assessgap.com/healthz                                  # ok
SMOKE_LANGS=1 scripts/smoke.sh https://assessgap.com                    # add SMOKE_LAKE=1 if Lake is on
curl -sS https://assessgap.com/es | grep -o 'aria-current="true"' | wc -l   # 2: the strip and the footer
curl -sS https://assessgap.com/sitemap.xml | grep -c '<loc>https://assessgap.com/es'   # as many as English <loc>s
ssh assessgap-web 'systemctl show assessgap -p MemoryCurrent'           # against MemoryMax=600M
```

With `SMOKE_LANGS=1` the smoke requires: `/es` and `/pl` in their language with the strip (current language marked, English linked), a township page's self-canonical and `hreflang` alternates (en, es, pl, x-default), a Polish check page that isn't indexed, a translated 404 whose language links lead to each home, the Spanish packet page's PDF link marked English, the sitemap's alternates, and `robots.txt` disallowing `/es/search` and `/pl/search`.

Then by hand, on a phone, in each language: the home page, one check through its steps (golden PIN 13331030130000) and a township page. The strip is one line at 320 px, tapping a language opens the same page in it, and the footer says the page was translated with AI and links to the English page.

**Weekly refresh.** In the operations repo's `ops/weekly-refresh.sh`, pass the switch to the smoke the way it does Lake's, so a broken language fails the refresh's smoke instead of being detected as off:

```sh
langs=0; ssh -n assessgap-web 'test -s /etc/assessgap/langs.env' && langs=1
SMOKE_LAKE=$lake SMOKE_LANGS=$langs scripts/smoke.sh https://assessgap.com >> data/smoke.log 2>&1
```

Without that edit the smoke still passes: with `SMOKE_LANGS` unset it checks whichever state `/es` shows.

## 4. Tell search engines (Claude, then the owner)

The sitemap now lists every page in each language, each with its alternates. Submit the new URLs through IndexNow (Bing, Yandex and others; Google reads the sitemap):

```sh
go build -o bin/ ./cmd/assessgap
curl -sS https://assessgap.com/sitemap.xml | grep -oE '<loc>https://assessgap.com/(es|pl)(/[^<]*)?</loc>' | sed -E 's#</?loc>##g' > data/langs-urls.txt
wc -l < data/langs-urls.txt                                   # twice the English pages
bin/assessgap indexnow -from data/langs-urls.txt -n           # dry run: the URLs and the request
bin/assessgap indexnow -from data/langs-urls.txt
```

Owner, in Search Console: resubmit `https://assessgap.com/sitemap.xml`, then over two weeks watch Pages (indexing of `/es/` and `/pl/`) and any hreflang errors.

## 5. Turn the languages off

On the server:

```sh
sudo rm /etc/assessgap/langs.env && sudo systemctl restart assessgap
```

Then `SMOKE_LANGS=0 scripts/smoke.sh https://assessgap.com`: `/es` and `/pl` are 404 again, no page links to them and the sitemap drops them. English pages go back to exactly what they were before step 2.

Email links already sent while a language was on keep working: `/es/confirm?t=…` and `/es/unsubscribe?t=…` (the one-click unsubscribe too) answer in English while the language is off. New emails link to English. Search engines drop the `/es` and `/pl` URLs as they find the 404s; to speed that up, submit the same `data/langs-urls.txt` through IndexNow again.

## Not built yet

- A suggestion banner for readers whose browser prefers Spanish or Polish (designed in the language-selector design doc, built only if launch numbers show es/pl readers aren't finding the strip).
- Remembering a reader's language (a cookie); carrying unsaved answers over a switch; the strip inside the details panel.
- The emails' own words in Spanish and Polish (#221, second half).
