# Cook County Assessor: appeal windows, triads and the order of the stages

All facts checked **2026-12-06** against official pages only: the Cook County Assessor (cookcountyassessoril.gov), the Board of Review (cookcountyboardofreview.com) and the Property Tax Appeal Board (ptab.illinois.gov). Each page was fetched with `curl` and a plain user agent, read by one agent, then re-read by a second agent told to disprove each fact (`docs/dev/2026-12-06-assessor.md` has the method and the review). "Not confirmed" means no official page we read states it. `internal/assessor` holds the dates and triads below; update both together.

Short names for sources used below:
- **Calendar**: the Assessor's "Assessment & Appeal Calendar", https://www.cookcountyassessoril.gov/assessment-calendar-and-deadlines ("Last updated: 12/4/2026" when read)
- **TaxSystem**: "Cook County Property Tax System", https://www.cookcountyassessoril.gov/cook-county-property-tax-system
- **TownshipAssessors**: "Cook County Township Assessors", https://www.cookcountyassessoril.gov/cook-county-township-assessors
- **Valuation**: "Valuation Reports", https://www.cookcountyassessoril.gov/valuation-reports
- **Appeals**: the Assessor's appeals overview, https://www.cookcountyassessoril.gov/appeals
- **Residential**: https://www.cookcountyassessoril.gov/residential-appeals
- **Online**: "File an Appeal Online", https://www.cookcountyassessoril.gov/online-appeals
- **Rules**: the Assessor's official appeal rules, https://www.cookcountyassessoril.gov/official-appeal-rules-cook-county-assessor
- **BOR FAQ**: https://www.cookcountyboardofreview.com/about/frequently-asked-questions
- **TownPDF**: the Board's 2026 session dates, https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2026-08/2026TOWNSHIPOPEN-CLOSE.pdf
- **PTAB**: https://ptab.illinois.gov/getStarted.html

---

## 1. Triads and reassessment years

- "Reassessment of property in Cook County is done within a triennial cycle, meaning it occurs every three years." (TaxSystem) The Calendar says the same: "a property is reassessed once every three years. A property's reassessment year depends on the township in which the property is located."
- TaxSystem lists the triads, verbatim (line breaks collapsed):
  - "City of Chicago Reassessment Years: 2024 and 2027 Townships Hyde Park Jefferson Lake Lakeview North Rogers Park South West"
  - "North Suburban Reassessment Years: 2022 and 2025 Barrington Elk Grove Evanston Hanover Leyden Maine New Trier Niles Northfield Norwood Park Palatine Schaumburg Wheeling"
  - "South and Western Suburb Reassessment Years: 2023 and 2026 Berwyn Lyons River Forest Bloom Oak Park Riverside Bremen Orland Stickney Calumet Palos Thornton Cicero Proviso Worth Lemont Rich"
- TownshipAssessors gives the same years per column: "Triennial reassessments: 2022, 2025" (north), "2024, 2027" (city), "2023, 2026" (south and west), with the same north and south/west townships.
- TaxSystem's "North", "South" and "West" are North Chicago, South Chicago and West Chicago townships: Valuation's "2024 City of Chicago" and "2021 Chicago Reassessments" tabs list "Rogers Park Township … West Chicago Township … Jefferson Township … North Chicago Township … South Chicago Township … Lake Township … Lake View Township … Hyde Park Township".
- 8 + 13 + 17 = 38 townships, matching the Assessor's news filter (38 names). One Assessor page, "How Properties Are Valued" (cookcountyassessoril.gov/how-properties-are-valued), says "36 areas called townships"; we treat that as an error on that page.
- **The City of Chicago is reassessed in 2027.** That year is stated on two pages (TaxSystem, TownshipAssessors).
- **North 2028, south and west 2029: derived, not stated.** No page we read names 2028 or 2029. They follow from the stated years (2025, 2026) and the stated three-year cycle. `assessor.Triad.Derived` marks them, and the site says "every three years" next to them.
- 2026: "In 2026, the south and west suburbs of Cook County will undergo reassessment … Properties in the north suburbs, and City of Chicago only undergo reassessment if there is a change due to division work, permit applications, or other special circumstances." (Calendar) Valuation: "This year, in 2026, the south and west suburbs of Cook County is scheduled to be reassessed."
- The Calendar's history links are titled "2025 Assessment Calendar: North Suburbs", "2024 … City of Chicago", "2023 … South and West Suburbs", "2022 … North Suburbs", consistent with the above.

## 2. How the Assessor posts and runs its windows

- The Calendar "contains a list of every township in Cook County along with the reassessment mailing dates and timeframe in which appeals may be filed. Property owners are allowed to file an appeal with the Assessor's Office and at the Board of Review, both dates can be found below."
- In a reassessment year: "When a township "opens" property owners will receive a Reassessment Notice in the mail … The date on which a township opens for appeal is listed below. A property owner has until the date listed under "last file date" to file an appeal if they choose to do so." (Calendar, south and west section)
- In the other two triads the Assessor still opens every township: "Even though the townships listed below are not scheduled to be reassessed in 2026, property owners still have an opportunity to file an appeal. When a township opens, the appeal filing deadline will be listed below." There, a notice goes only to a property reassessed because of "division work, permit applications, or other special applications". (Calendar, north and city section)
- So the site calls the calendar's "Reassessment Notice Date" the day a township **opens**, and its "Last File Date" the **last day to file**.
- Window length: "Typically, you have 30 days to file an appeal after receiving your reassessment notice. The last date to file an appeal for that year is printed on your notice." (Appeals; Residential says the same.) In the 2026 rows the last file date is 42 to 47 days after the notice date. The site states the posted dates and never a computed length.
- "An appeal can only be filed during certain timeframes … Starting a file before your township is open may result in a deleted file." (Online)
- Rule 10: "An appeal plus all supporting documentation (evidence) must be filed on or before the official appeal closing date for the Township … These are "hard" deadlines – the CCAO will not accept any appeal or supporting documentation after the township closing date, except in cases of CCAO system error." (Rules)
- "Updated values take an additional business day to appear online from the mail date." The "published" date is when the roll appears in a print newspaper. (Calendar)
- **The status labels go stale.** On 2026-12-06 the Calendar still said Rich was "Open For Appeals Until 12/4/2026". `assessor.StatusOf` works from the dates, never the label.
- Missed it: "If you miss your appeal period in your reassessment year, you may appeal the following year when your township is open for appeals." (Appeals)
- Filing: "You do not need to hire anyone to file an appeal for you. Filing an appeal is free and can be done online" (Appeals). Rule 5: "No party is required to be represented by an attorney or other agent when filing an appeal at the CCAO". Online: "An email address is required to create an account. A Filing ID and Docket Number will be created and emailed to you … The results of your application will be sent by mail."
- Evidence timing is stated two ways: Online says "Filers can attach additional documents for an application that has been "submitted" if the township is still open for appeal", while Residential says "any data and documentation supporting the appeal must be submitted concurrently with the appeal". The site doesn't describe Assessor evidence rules; it links the Assessor's pages.

## 3. 2026 Assessor windows (history)

From the Calendar, as read on 2026-12-06. Dates are notice date → last file date. All 38 townships have a 2026 window; this is `assessor.Windows`.

| Township | Triad | Notice (opens) | Last file date |
|---|---|---|---|
| River Forest | South/west | 4/20/2026 | 6/2/2026 |
| Riverside | South/west | 4/24/2026 | 6/8/2026 |
| Oak Park | South/west | 5/6/2026 | 6/18/2026 |
| Berwyn | South/west | 5/20/2026 | 7/6/2026 |
| Palos | South/west | 6/3/2026 | 7/17/2026 |
| Cicero | South/west | 6/17/2026 | 7/31/2026 |
| Stickney | South/west | 6/29/2026 | 8/12/2026 |
| Lyons | South/west | 7/23/2026 | 9/3/2026 |
| Bremen | South/west | 8/12/2026 | 9/24/2026 |
| Lemont | South/west | 8/17/2026 | 9/29/2026 |
| Calumet | South/west | 8/20/2026 | 10/2/2026 |
| Worth | South/west | 9/1/2026 | 10/15/2026 |
| Proviso | South/west | 9/14/2026 | 10/27/2026 |
| Orland | South/west | 9/24/2026 | 11/6/2026 |
| Thornton | South/west | 10/8/2026 | 11/23/2026 |
| Rich | South/west | 10/21/2026 | 12/4/2026 |
| Bloom | South/west | 11/3/2026 | 12/17/2026 |
| Norwood Park | North | 4/13/2026 | 5/26/2026 |
| Evanston | North | 4/22/2026 | 6/4/2026 |
| New Trier | North | 5/7/2026 | 6/22/2026 |
| Maine | North | 6/5/2026 | 7/21/2026 |
| Elk Grove | North | 6/22/2026 | 8/4/2026 |
| Northfield | North | 7/24/2026 | 9/4/2026 |
| Barrington | North | 8/11/2026 | 9/23/2026 |
| Leyden | North | 8/31/2026 | 10/14/2026 |
| Wheeling | North | 9/9/2026 | 10/22/2026 |
| Palatine | North | 9/22/2026 | 11/4/2026 |
| Schaumburg | North | 10/6/2026 | 11/19/2026 |
| Niles | North | 10/20/2026 | 12/3/2026 |
| Hanover | North | 10/22/2026 | 12/7/2026 |
| Rogers Park | City | 4/17/2026 | 6/1/2026 |
| Lake View ("Lakeview") | City | 5/28/2026 | 7/13/2026 |
| West Chicago | City | 7/10/2026 | 8/21/2026 |
| Hyde Park | City | 8/26/2026 | 10/8/2026 |
| Lake | City | 9/16/2026 | 10/29/2026 |
| Jefferson | City | 9/29/2026 | 11/12/2026 |
| North Chicago | City | 10/9/2026 | 11/24/2026 |
| South Chicago | City | 10/30/2026 | 12/15/2026 |

On 2026-12-06, Bloom, Hanover and South Chicago are open. The Calendar also lists each township's "Date A-Roll Certified", "Date A-Roll Published", Board of Review dates and a "Pass" number (1 or 2; no page explains it). The site doesn't use those.

## 4. 2027 windows

**Not posted yet.** The Calendar has no "2027" anywhere (checked 2026-12-06), and no Assessor news item or page we read gives a 2027 date. Valuation's 2026 note ("Property owners in the south and west suburbs will begin receiving Reassessment Notices in the mail in late April") has no 2027 equivalent. The site never predicts a 2027 date from past years.

## 5. The order of the stages

1. **Assessor.** The Calendar posts each township's window. Rule 24: "The CCAO does not provide re-reviews of its assessment appeals. If taxpayer does not agree with an assessment appeal decision by the CCAO regarding the valuation of their property, taxpayer may file a further assessment appeal with the Cook County Board of Review." (Rules)
2. **Board of Review.** "When each township reassessment is completed by the Assessor, property owners may appeal the assessment set by the Assessor at the Board. The Board decision sets the final county valuation on the property for that tax year." (BOR FAQ) The Board's windows are in [bor-filing-facts.md](bor-filing-facts.md) §1.
3. **PTAB or the circuit court.** "After first appealing to the Board of Review, you may choose to appeal further to the Cook County Circuit Court or the Property Tax Appeal Board (PTAB)" (BOR FAQ). PTAB's 30-day deadline is in bor-filing-facts.md §8.

**An Assessor appeal isn't required before the Board.** No page says it is. The Board: "Can I file an appeal even if I have received a reduction with the Assessor's office? Yes. The Board is not bound by the final determination of the Assessor. You are at no disadvantage if the Assessor has granted or denied a request to reduce the assessment." (BOR FAQ) PTAB: "In Cook County, taxpayers can file an appeal with the County Assessor or the County Board of Review." The site states the order and these quotes, never which office to file at.

The Assessor's 2026 Appeal Guidelines (https://prodassets.cookcountyassessoril.gov/s3fs-public/event/2026%20Appeal%20Guidelines%203.13.2026.pdf) say that after a Board decision taxpayers "should appeal to either PTAB or the Circuit Court rather than going back to the Assessor to "appeal" via the Certificate of Error process". That sentence is about Certificates of Error only.

## 6. Board of Review reopenings

**None posted.** TownPDF (modified 2026-12-01) lists groups 1–5 exactly as on 2026-12-02 and marks no township reopened or extended. Its only related columns are "RE-REVIEW OPEN" and "RE-REVIEW CLOSED" (Rule 26 re-reviews after decisions: group 1 10/26–10/28/2026, group 2 12/2–12/4/2026), which aren't filing windows. The Board's news page has one item (December 1, 2026, commissioners sworn in). The Board's site search ignores the search word, so a reopening could only be found by reading these pages. `bor.Group.Reopened` exists so a reopening can be marked when one is posted.

## 7. What we couldn't verify

- Which year North and south/west are reassessed next is derived (§1), not stated.
- When the 2027 City windows open. Nothing is posted (§4).
- What the Calendar's "Pass 1" / "Pass 2" mean.
- The Board's "Property tax overview" PDF (cookcountyboardofreview.com, 2024-04) had no extractable text.
- The triad map on the Calendar is an image ("20260401_reassessmentCycle_southWestSuburbs-2026_forWeb.png"); township lists come from the text pages above.
