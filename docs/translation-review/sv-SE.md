# Review of the Swedish (sv-SE) texts

Step L4 of the translation plan. The Swedish texts in `translations/sv-SE/` are complete (every key of en-US) and pass the automatic checks: every key exists, placeholders (`%1`), progress-window fields (`#1####`) and line breaks are the same as in English. What those checks cannot judge is listed here and in [`sv-SE.csv`](sv-SE.csv), for a native speaker with accounting knowledge.

How to review: answer the questions below, then go through the CSV (it opens in a spreadsheet) by category, the lowest number first. Write *yes* when a text is right; otherwise the better text. Texts not in the CSV can be read in the YAML files; the agreed words are in [`../translation-glossary.md`](../translation-glossary.md).

## 1. Decisions

1. Amounts in local currency are marked **(SEK)**, as nb-NO writes (NOK). Or **(BV)** (basvaluta), which also fits a company whose local currency is not SEK?
2. The general ledger is **Redovisning** (*Redovisningskonto*, *Redovisningstransaktion*, *Redovisningsjournal*) — the project owner's decision; please confirm it reads naturally.
3. Messages address the user as **du**. Keep?
4. Cards and lists are compound words (*Kundkort*, *Kundlista*). Keep?
5. Report and routine names are "Object – activity" with a dash and a small letter (*Kund – lista*, *Redovisningsjournal – test*). Keep?
6. Customer/vendor fields: Sell-to Customer No. is **Kundnr (förs.)**, Bill-to **Fakturakundnr**, Buy-from Vendor No. **Leverantörsnr (inköp)**, Pay-to **Betalningsmottagarnr** — the glossary proposed (köpare)/(säljare). Which?
7. Dates are shown 2026-12-26 (ISO, as Swedish users write them) and typed in many forms. OK?

## 2. What the CSV holds

| Category | Rows | What to check |
|---|---|---|
| 2 term | 650 | The text does not use the glossary word for a term in it. Either the text is wrong, or the glossary should allow this word (abbreviations in narrow columns are often fine). |
| 3 one English text, several translations | 16 | The same English text is translated in different ways in different places. Pick one, unless the context needs both. |
| 3 placeholder grammar | 26 | An article or pronoun stands before a placeholder; the word put in (a table or field name) must fit it. |
| 4 same text for different meanings | 74 | Two menu entries, actions or messages with different English texts have the same translation. Mostly fine (the English differs only in form); check the ones shown together. |
| 5 longer than English | 268 | Much longer than the English caption; list columns and report headings are narrow. A shorter form? |
| 5 same as English | 197 | The text is the English one. Right for words such as Status or Budget; otherwise not translated. |
| 6 read: amounts in words on checks | 12 | The words printed on checks for the amount. Must be the correct written form of numbers. |
| 6 read: main menu | 399 | Every main menu entry: the words users see first. |
| 6 read: printed document headings | 36 | Headings printed on documents sent to customers and vendors. |

## 3. Glossary words the texts mostly do not use

For these terms, at least half of the texts containing the English term use another word than the glossary. The glossary or the texts must change; the CSV lists every text (category *2 term*).

| English | Glossary | Texts not using it | Example |
|---|---|---|---|
| Reminder | Betalningspåminnelse | 64 of 110 | Reminder/Fin. Charge Entries → Påminnelse-/räntefakturatransaktioner |
| Document Date | Verifikationsdatum | 59 of 59 | Document Date → Dokumentdatum |
| Tax Liable | Momspliktig | 31 of 31 | Tax Liable → Skattepliktig |
| Open | Öppen | 26 of 46 | GLBudget-Open → Redovisningsbudget – öppna |
| Tax Registration No. | Momsregistreringsnr | 9 of 9 | Tax Registration No. → Skatteregistreringsnr |
| Sales Shipment | Försäljningsleverans | 7 of 7 | Posted Sales Shipment → Bokförd följesedel |
| G/L Entry | Redovisningstransaktion | 5 of 6 | G/L Entry No. → Redovisningslöpnr |

## 4. Same caption for different fields or options

These need a fix: within one table or report, two different things have the same name.

| Where | Text now | English |
|---|---|---|
| – | none left: the ones found were fixed before the review | |

## 5. Known points

- Some messages put an English word into a placeholder: the operation in "no permission to %1 the table" (*read*, *modify*). This is a code issue for every language (nb-NO and da-DK too) and is fixed in the code, not in the texts.
- Option values that are blank in English (" ") stay blank.
- Before the review, menu entries and actions were given the caption of the page or report they open, and two fields of one table no longer share a caption. The texts left in category 3 mostly differ on purpose (sales *Auftrag* / purchase *Bestellung*, a column abbreviation); say so where they should not.
- Texts an app brings are not part of this review.
