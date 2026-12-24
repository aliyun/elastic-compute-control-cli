# Dependency security exceptions

An accepted exception records why an open Dependabot alert does not affect
ecctl in practice, who approved the decision, and when to revisit it. Record
the evidence, owner, mitigation, and review date here before a maintainer
dismisses an alert, and revisit the decision when the dependency, its usage,
or the advisory changes. [Dependency security](dependency-security.md) covers
triage, validation, and the weekly open-queue review.

## domutils in website (alerts 120–125)

Status: accepted not-affected exception, approved on 2026-12-24 by maintainer
79987 (奇潭) in
[#323](https://github.com/aliyun/elastic-compute-control-cli/issues/323).
The original request to upgrade every `domutils` copy to 4.1.0 was replaced
by this exception because no compatible upgrade path exists today. No
dependency change ships with this record; a maintainer dismisses the alerts
with reason `not_used` and a link to this entry.

| Alert | Advisory | Severity | Vulnerable function | Affected range | First patched |
| --- | --- | --- | --- | --- | --- |
| [120](https://github.com/aliyun/elastic-compute-control-cli/security/dependabot/120) | [GHSA-pvqx-4ghw-x6gp](https://github.com/advisories/GHSA-pvqx-4ghw-x6gp) | medium | `compareDocumentPosition` / `uniqueSort` | >= 1.5.0, <= 4.0.2 | 4.1.0 |
| [121](https://github.com/aliyun/elastic-compute-control-cli/security/dependabot/121) | [GHSA-5pwf-qwq7-cwxj](https://github.com/advisories/GHSA-5pwf-qwq7-cwxj) | medium | `findOne` / `existsOne` / `getElementById` | >= 1.0.0, <= 4.0.2 | 4.1.0 |
| [122](https://github.com/aliyun/elastic-compute-control-cli/security/dependabot/122) | [GHSA-f3vc-4w2g-4762](https://github.com/advisories/GHSA-f3vc-4w2g-4762) | medium | `getText` / `textContent` / `innerText` | >= 1.1.0, <= 4.0.2 | 4.1.0 |
| [123](https://github.com/aliyun/elastic-compute-control-cli/security/dependabot/123) | [GHSA-qx47-vpjg-465w](https://github.com/advisories/GHSA-qx47-vpjg-465w) | medium | `find` / `findAll` and derived helpers | >= 3.1.0, <= 4.0.2 | 4.1.0 |
| [124](https://github.com/aliyun/elastic-compute-control-cli/security/dependabot/124) | [GHSA-42h4-gpjh-8xhf](https://github.com/advisories/GHSA-42h4-gpjh-8xhf) | high | `removeSubsets` | >= 1.3.0, <= 4.0.2 | 4.1.0 |
| [125](https://github.com/aliyun/elastic-compute-control-cli/security/dependabot/125) | [GHSA-67qx-9g9r-35qr](https://github.com/advisories/GHSA-67qx-9g9r-35qr) | high | `getFeed` (incl. htmlparser2 `parseFeed`) | >= 2.8.0, <= 4.0.2 | 4.1.0 |

`website/package-lock.json` resolves two copies:

- `node_modules/domutils@3.2.2`, required by `cheerio@1.0.0-rc.12` (via
  `@docusaurus/plugin-content-blog`), `cheerio-select@2.1.0`,
  `css-select@5.2.2`, `htmlparser2@8.0.2`, and the nested `cheerio@1.2.0` and
  `htmlparser2@10.1.0` under `@easyops-cn/docusaurus-search-local`.
- `node_modules/renderkid/node_modules/domutils@2.8.0`, required by the
  nested `css-select@4.3.0` and `htmlparser2@6.1.0` under `renderkid@3.0.0`
  (via `pretty-error@4.0.0`, webpack error formatting). This copy falls in
  every listed range except GHSA-qx47-vpjg-465w, which starts at 3.1.0.

### Why the alerts do not affect ecctl

All six advisories are denial-of-service issues: attacker-controlled, deeply
nested or very wide HTML/XML input drives super-linear CPU or memory use in
the listed functions. The website build parses only maintainer-authored,
reviewed docs content, and the published artifact is a static site that never
runs `domutils` against untrusted input. Real exposure is low, which is the
basis the maintainer accepted.

### Why 4.1.0 cannot be adopted yet

domutils 4.0.0 made the package ESM-only and removed the deprecated exports
`isTag`, `hasChildren`, `isText`, `isCDATA`, `isComment`, `isDocument`, and
`findOneChild`; 4.1.0 and 4.1.2 do not restore them. `cheerio-select@2.1.0`
(the latest release) calls `DomUtils.isTag` in its core select and filter
paths, and `css-select@5.2.2` and `css-select@4.3.0` call `adapter.isTag`
through the default domutils adapter. In an isolated scratch install with an
npm override forcing `domutils@4.1.0`, `cheerio@1.0.0-rc.12` and
`cheerio@1.2.0` fail on the simplest selection (`$('li')`) with
`TypeError: adapter.isTag is not a function`. No upstream release closes the
gap: cheerio 1.2.0 still requires `domutils ^3.2.2` and cheerio-select 2.1.0
still requires `^3.0.1`. Both cheerio copies sit on the website build path,
so any override that pulls domutils >= 4.1.0 into them breaks
`make review-website`. The renderkid-nested copy has no safe override either:
its `css-select@4.3.0` also calls `adapter.isTag`, and no 2.x or 3.x release
escapes the GHSA-5pwf-qwq7-cwxj range.

### Mitigation

- Website content is maintainer-authored and reviewed before merge; the
  build does not process untrusted HTML/XML, and the published site is
  static.
- The weekly open-queue review keeps these alerts and this exception
  visible until they are dismissed.
- Track upstream cheerio and cheerio-select for a domutils-4 compatible
  release and prefer upgrading over extending the exception.

### Owner and review

- Owner: maintainer 79987 (奇潭), who approved the not-affected dismissal on
  2026-12-24 in #323 and changed the acceptance from Fixed to dismissed.
- Review date: 2027-01-24. Re-evaluate earlier when cheerio or cheerio-select
  ships a domutils-4 compatible release, the website starts processing
  untrusted input, an advisory gains impact beyond denial of service or a
  wider range, or the lockfile's `domutils` copies change.
- Dismissal is a maintainer action on GitHub with reason `not_used`; agents
  cannot dismiss Dependabot alerts.
