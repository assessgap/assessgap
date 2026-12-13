# Writing for the site

AssessGap's readers are Cook County homeowners. Most of them have a tax bill in one hand and a phone in the other. Write the way a sharp neighbor who works for the county would explain it at the kitchen table: plainly, briefly, with the number first.

This applies to everything a person reads: pages, report sentences (`internal/comps`), the PDF, CLI output, emails, PR summaries meant for the maintainer. The scope line in [AGENTS.md](../AGENTS.md) still wins. These rules decide how to say a fact, never whether a disclaimer can go.

## The rules

1. **Lead with the fact, in the reader's terms.** "Your building is assessed at $13.90 per sq ft. Similar homes nearby: $13.75." Not "This report compares the assessed value of your building…".
2. **Say it once.** A disclaimer, a definition or an explanation appears once per page, where the reader needs it. Don't restate a number in the caption under it. If two sections explain the same thing, delete one.
3. **Short sentences, plain verbs.** Use "is", "has" and "shows", not "serves as", "stands as", "provides" or "features". Split any sentence with more than one "which", "but" or "so".
4. **Specific over general.** Name the office, the form, the date, the count. "The Board of Review" not "the relevant authorities"; "170 appeals" not "a significant number of appeals".
5. **Talk to the reader.** "you" and "your home", with contractions ("don't", "isn't", "you'll"). We are "we". Don't call the product by name in the middle of its own pages ("AssessGap compares…"). The header already says where they are.
6. **No sales voice.** We're a free public tool, not a pitch. No exclamation marks and no "simply", "easily", "powerful" or "seamless". Don't promise outcomes.
7. **Headings say what's there.** "Homes like yours assessed lower", not "Summary" or "Your options". Sentence case.

## Patterns to cut

These mark text as machine-written (see Wikipedia's [Signs of AI writing](https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing)). Search for them before you push copy.

| Pattern | Instead |
|---|---|
| Inflated words: crucial, pivotal, key (as an adjective), robust, comprehensive, seamless, valuable, vital, enhance, leverage, foster, underscore, highlight (as a verb), showcase, landscape, navigate, delve, empower, ensure, streamline | the plain word, or nothing |
| Copula dodges: "serves as", "stands as", "acts as", "boasts", "features" | "is", "has" |
| Negative parallels: "not just X but Y", "it's not X, it's Y", "X rather than Y" as a flourish | say Y |
| Reflexive threes: "fast, free, and private"; "size, age, and style" when only two matter | the items that are true and matter |
| Trailing significance: "…, making it easier to…", "…, helping you…", "…, so you can decide" | end the sentence at the fact |
| Throat-clearing: "It's important to note", "Keep in mind", "Please note", "In summary", "Overall" | delete it |
| Hedge stacks: "may potentially", "can help to", "generally tends to" | one hedge, or none if the fact is a fact |
| The same caveat repeated in every section | once, where it matters |
| Bold labels with colons in every bullet; emoji; Title Case Headings | prose, or a plain list |
| Em dashes as all-purpose glue | a period, a comma or parentheses |

## Required lines, said once

The scope line needs a few statements. Each appears once per page, in the place it applies, in the shortest form that's still true:

- **Past outcomes:** "Past results for people who chose to appeal, not a prediction for any one home." (`views.PastResults`) It goes next to the first outcome rate on the page. The exceptions are pages whose tables are read on their own: a township page, which shows the Board's and the Assessor's outcomes in two tables (the Assessor's folded), and `/il/cook/data`, whose tables by year and class (some folded) each quote rates; each table gets the line after it.
- **Not an appraisal:** once, in the report's footnote and in the footer.
- **Not legal advice / not affiliated:** the footer covers it. Don't repeat it in the body.

## Check before you push

- Read it aloud. If you wouldn't say it to a neighbor, rewrite it.
- Cut a third. Most first drafts survive it.
- Run `scripts/copycheck.sh`, which flags the inflated words and stock phrases above in templates and report strings.
