<p align="center">
  <img src=".github/assets/banner.svg" alt="coiffeur-www - demo website of a fictional hair salon with a PHP booking form, checked in CI and deployed to the hosting" width="100%">
</p>

<p align="center">
  <a href="https://github.com/benascode/coiffeur-www/actions/workflows/ci.yml"><img src="https://github.com/benascode/coiffeur-www/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="License: MIT"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/go-1.27.4-00ADD8?logo=go&logoColor=white" alt="Go 1.27.4"></a>
  <a href="https://www.php.net/"><img src="https://img.shields.io/badge/php-8.3-777BB4?logo=php&logoColor=white" alt="PHP 8.3"></a>
  <a href="https://nodejs.org/"><img src="https://img.shields.io/badge/node.js-26.14.0-5FA04E?logo=nodedotjs&logoColor=white" alt="Node.js 26.14.0 (lint only)"></a>
</p>

<p align="center">
  <a href="https://html.spec.whatwg.org/"><img src="https://img.shields.io/badge/html-5-E34F26?logo=html5&logoColor=white" alt="HTML5"></a>
  <a href="https://developer.mozilla.org/en-US/docs/Web/CSS"><img src="https://img.shields.io/badge/css-no%20framework-663399?logo=css&logoColor=white" alt="CSS"></a>
  <a href="https://developer.mozilla.org/en-US/docs/Web/JavaScript"><img src="https://img.shields.io/badge/javascript-vanilla-F7DF1E?logo=javascript&logoColor=black" alt="JavaScript"></a>
  <a href="https://eslint.org/"><img src="https://img.shields.io/badge/eslint-lint-4B32C3?logo=eslint&logoColor=white" alt="ESLint"></a>
  <a href="https://github.com/GoogleChrome/lighthouse-ci"><img src="https://img.shields.io/badge/lighthouse%20CI-budgets-F44B21?logo=lighthouse&logoColor=white" alt="Lighthouse CI"></a>
  <a href="https://github.com/features/actions"><img src="https://img.shields.io/badge/github%20actions-CI%2FCD-2088FF?logo=githubactions&logoColor=white" alt="GitHub Actions"></a>
  <a href="https://docs.gitlab.com/ci/"><img src="https://img.shields.io/badge/gitlab%20ci-fallback-FC6D26?logo=gitlab&logoColor=white" alt="GitLab CI"></a>
</p>

# coiffeur-www

Demo website of **SCHNITT & SEELE**, a fictional hair salon in Zurich:
plain HTML, CSS and JavaScript without a framework, in German, English,
French and Italian. A small Go build step turns the sources into one
static page per language. Booking requests are sent by a small PHP script on the
same webspace. Names, address and phone number are made up; the site says
so in the footer and asks search engines not to index it.

## Contents

- [Features](#features)
- [How it works](#how-it-works)
- [Requirements](#requirements)
- [Booking form setup](#booking-form-setup)
- [Deployment](#deployment)
- [Editing content](#editing-content)
- [Security](#security)
- [Development](#development)
- [License](#license)

## Features

- Four languages (DE default at `/`, EN `/en/`, FR `/fr/`, IT `/it/`), each
  a complete static page with `hreflang` links, canonical URL, translated
  title and description and a sitemap; all texts are in the HTML, so search
  engines and link previews see every language. The language picked in the
  navigation is remembered in `localStorage` and opened again on the next
  visit to `/`. There is no automatic redirect by browser language (search
  engines advise against it).
- Build (`sitectl build`): bundles and minifies CSS and JavaScript per page
  and names every asset after its content (`style.<hash>.css`), so
  browsers cache assets for a year and still get every change at once.
- Link previews (Open Graph, Twitter card) with a 1200×630 image; SVG
  favicon.
- Booking form (service, stylist, date, time, contact details) sent via
  `contact.php` and authenticated SMTP; spam protection without captcha or
  cookies (honeypot field, minimum fill time, rate limit per IP).
- Self-hosted Cormorant Garamond and Jost fonts (no Google Fonts); images
  as WebP without metadata; hero video self-hosted (WebM and MP4).
- Google Maps embed in the contact section (the only third-party content).
- Security headers (CSP, HSTS incl. subdomains, ...), `noindex` and
  caching rules in `.htaccess`.
- CI lints HTML, CSS, JavaScript, PHP and Go, runs the Go tests and
  measures the built site with Lighthouse; every green push to `main` is
  built and deployed by `sitectl` (Go) with `rsync`, after approval.

## How it works

```mermaid
flowchart LR
  dev[push to main] --> ci[CI: lint, php, go, lighthouse]
  ci -->|green| approve{Approval}
  approve --> deploy[Deploy: sitectl build + rsync]
  deploy --> hp[(Hostpoint webspace)]
  visitor[Visitor] -->|HTTPS| hp
  hp -->|contact.php, SMTP over TLS| mail[(Mailbox)]
```

1. A push or pull request runs the `CI` workflow (`lint`, `php`, `go-lint`,
   `go-test`, `lighthouse`). `lighthouse` builds the site and fails if
   accessibility, best practices or SEO drop below 95; the reports are
   kept as a workflow artifact.
2. On a push to `main`, after all checks passed, the `deploy` job in `CI`
   waits for approval in the `hostpoint` environment, then builds
   `sitectl` (Go, in `go/`), builds the site from `apps/` into `dist/`,
   checks all settings, writes the booking form configuration on the
   server and mirrors `dist/` to the web root with `rsync --delete`.
3. The booking form posts to `contact.php`, which validates the input and
   sends a plain text e-mail with `Reply-To` set to the visitor's address.

## Requirements

| What | Where |
|---|---|
| Hostpoint webspace with SSH access and PHP 8.3+ (`openssl`, `mbstring`) | Hostpoint Control Panel |
| Mailbox for sending | Hostpoint Control Panel → E-Mail |
| SSH key pair for the deploy (public key in the Control Panel) | GitHub environment `hostpoint` |
| Node.js 26 (only for running the linters locally) | your machine |

## Booking form setup

Sender, recipient and SMTP login come from the deploy environment; the
password is never stored in this repository. On every deploy the job writes
`~/private/coiffeur-contact.json` (mode 0600, **outside the web root**) on
the server; the password reaches it through the environment and stdin, not
the command line. The file name is specific to this site, so it can share a
webspace with other sites.

| Name | Secret | Default / example | Meaning |
|---|---|---|---|
| `CONTACT_FROM` | either | `noreply@example.com` | sender; must be the SMTP mailbox |
| `CONTACT_TO` | either | `bookings@example.com` | receives the requests |
| `SMTP_USER` | either | `noreply@example.com` | mailbox login |
| `SMTP_PASSWORD` | yes | | mailbox password |
| `SMTP_HOST` | no | `asmtp.mail.hostpoint.ch` | SMTP server (implicit TLS) |
| `SMTP_PORT` | no | `465` | SMTP port |
| `CONTACT_RATE_LIMIT` | no | `5` | valid requests per IP and hour |

`contact.php` looks for the file two levels above its own folder
(`~/private/` when the site is in `~/www/<domain>/`); another path can be
set with the environment variable `COIFFEUR_CONTACT_CONFIG`. The deploy
checks all values before anything is published and replaces the file only
after a complete upload. Errors are written to the PHP error log; the
browser only gets a generic error code.

## Deployment

### GitHub Actions

Settings → Environments → `hostpoint` (deployment branches: `main` only,
required reviewer):

| Name | Secret | Example | Meaning |
|---|---|---|---|
| `SSH_PRIVATE_KEY` | yes | `-----BEGIN OPENSSH PRIVATE KEY-----...` | key registered in the Hostpoint Control Panel |
| `SSH_KNOWN_HOSTS` | either | output of `ssh-keyscan <host>`, checked against the Control Panel | pinned host key |
| `SSH_HOST` | either | `<server>.example.com` | SSH server |
| `SSH_USER` | either | `<user>` | SSH user |
| `REMOTE_TARGET` | either | `www/<domain>/` | web root, relative to the home folder, with trailing `/`; the deploy refuses anything else |
| `SITE_URL` | variable | `https://<domain>` | link shown on the deployment |
| booking form | | | see [Booking form setup](#booking-form-setup) |

"either" means: variable or secret, both work. In this public repository
the logs mask secrets; values stored as variables are shown in plain text.

The `deploy` job in `CI` runs after all checks passed on a push to `main`
and waits for approval; to deploy by hand, run `CI` on `main` (Actions →
CI → Run workflow), the checks run first. `rsync --delete` makes the web
root match `dist/`: anything uploaded there by other means is removed.

### GitLab CI (alternative)

`ci/gitlab-ci.yml` (set it under *Settings → CI/CD → General pipelines → CI/CD configuration file*) has the same jobs and uses the same variable names as
protected CI/CD variables with the **environment scope `hostpoint`**, so
only the deploy job receives them. The deploy job starts manually only;
make `hostpoint` a protected environment that only the owner may deploy
to. `SSH_PRIVATE_KEY` and `SSH_KNOWN_HOSTS`
should be of type *File* (multi-line values cannot be masked).

## Editing content

| What | File |
|---|---|
| All texts in DE / EN / FR / IT | `apps/i18n/<lang>.json` (same keys in every file; the build stops on a missing or extra key) |
| Domain, default language, `og:locale` per language | `apps/site.json` |
| Colours, fonts, layout | `apps/css/style.css`, `apps/css/fonts.css` |
| Imprint, privacy policy (German, sample texts) | `apps/pages/impressum.html`, `apps/pages/datenschutz.html` |
| Link preview image | `apps/assets/img/og-image.jpg` - 1200×630 JPEG (most apps do not show WebP previews) |
| Photos | `apps/assets/img/` - WebP without metadata; team 4:5 (640×800), philosophy 4:5 (800×1000), hero poster = first video frame (1280×720) |
| Hero video | `apps/assets/video/hero.webm`, `hero.mp4` - 1280×720, 25 fps, no audio, about 2 MB each; paused for visitors who prefer reduced motion |
| Services, stylists, time slots | `<select>` elements in `apps/index.html` **and** the lists `SERVICES`, `STYLISTS` (key and name for the e-mail), `TIMES` in `apps/contact.php` |

## Security

- `contact.php` accepts only `POST`, limits field lengths, rejects line
  breaks in single-line fields (no header injection), accepts only the
  services, stylists and time slots of the form and real dates up to about
  six months ahead, checks the e-mail address and verifies the SMTP server
  certificate.
- Spam: a hidden honeypot field and a minimum fill time of 3 seconds
  (measured in the browser).
- Rate limit: 5 valid requests per IP and hour (configurable); IPs are
  stored only as an HMAC hash, expired counters are deleted on the next
  request.
- `.htaccess`: CSP without inline scripts (`style-src` still allows inline
  styles, `frame-src` allows only Google Maps), HSTS with
  `includeSubDomains`, `nosniff`,
  `frame-ancestors 'none'`, `X-Robots-Tag: noindex`, no directory
  listings.
- Only the owner can deploy: the deploy job runs for pushes to `main` and
  manual runs from `main` only; the `hostpoint` environment (which holds
  all secrets) accepts the branch `main` only and needs the owner's
  approval. `main` is protected by a ruleset (pull request, green checks,
  no force push). Pull requests, also from forks, run `CI` without secrets
  and without the deploy job; there is no `workflow_run` or
  `pull_request_target` trigger.
- Actions run only GitHub-owned actions pinned to a commit SHA, with a
  read-only workflow token; workflows from outside contributors need
  approval.
- The deploy pins the SSH host key (`StrictHostKeyChecking=yes`); on the
  server the deploy key is limited with `restrict` in `authorized_keys`
  (no forwarding, no terminal).

## Development

```sh
# website linters (Node.js 26), run in lint/
cd lint && npm ci && npm run lint && cd ..
php -l apps/contact.php

# deploy tool (Go 1.27)
go -C go test -race ./...
go -C go run ./cmd/sitectl check      # validates the deploy settings from the environment
go -C go run ./cmd/sitectl build --site ../apps --out ../dist
go -C go run ./cmd/sitectl deploy --site ../dist --dry-run   # key: ~/.ssh/deploy_key or --key

# Lighthouse against dist/ (needs Chrome or Chromium; CHROME_PATH if not found)
cd lint && npm run lighthouse && cd ..
```

To preview, build and serve `dist/` with any static web server, e.g.
`python3 -m http.server -d dist`; the booking form needs a PHP server and
a configuration file.

To add a language: add `apps/i18n/<lang>.json` with all keys, its
`og:locale` in `apps/site.json` and a link `<a class="lang-btn"
href="index.html" data-lang="<lang>">` in the language switcher of
`apps/index.html`.

| Path | Purpose |
|---|---|
| `apps/` | sources of the website; `sitectl build` turns them into `dist/` (not committed), which is deployed |
| `apps/index.html`, `apps/pages/` | single-page site (translated), imprint and privacy policy (German only) |
| `apps/i18n/`, `apps/site.json` | translations and site settings, used by the build, not published |
| `apps/css/`, `apps/js/` | styles and scripts (bundled per page by the build) |
| `apps/assets/` | fonts (SIL OFL, `OFL-*.txt`) and images |
| `apps/contact.php` | booking form handler |
| `apps/.htaccess`, `apps/robots.txt` | Apache security headers, caching, `noindex` |
| `go/` | `sitectl`: builds the site, validates settings, writes the form configuration, runs rsync |
| `lint/` | pinned linters (htmlhint, stylelint, eslint), Lighthouse CI and their configuration |
| `.github/workflows/ci.yml` | `CI`: lint, php, go-lint, go-test, lighthouse, then deploy (main only, approval) |
| `ci/gitlab-ci.yml` | same pipeline for GitLab |

## License

The code is licensed under the [MIT License](LICENSE). The fonts in
`apps/assets/fonts/` are licensed under the SIL Open Font License 1.1. The
photos and the hero video (Pexels) are stock media under their own licence
and are not covered by the MIT License. SCHNITT & SEELE and all people named on the site are
fictional; product brands mentioned on the site belong to their owners.
