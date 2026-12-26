# Review of the German (de-DE) texts

Step L4 of the translation plan. The German texts in `translations/de-DE/` are complete (every key of en-US) and pass the automatic checks: every key exists, placeholders (`%1`), progress-window fields (`#1####`) and line breaks are the same as in English. What those checks cannot judge is listed here and in [`de-DE.csv`](de-DE.csv), for a native speaker with accounting knowledge.

How to review: answer the questions below, then go through the CSV (it opens in a spreadsheet) by category, the lowest number first. Write *yes* when a text is right; otherwise the better text. Texts not in the CSV can be read in the YAML files; the agreed words are in [`../translation-glossary.md`](../translation-glossary.md).

## 1. Decisions

1. Amounts in local currency are marked **(MW)** (Mandantenwährung). Keep, or another mark?
2. Messages address the user as **Sie**. Keep?
3. The company of the program is **Mandant**; running text says *Unternehmen*/*Firma*. Keep?
4. Fixed assets: **AfA** for Depreciation and **Sonder-AfA** for Write-Down in captions, *Abschreibung* in a few long texts. Keep?
5. Journals are **Buch.-Blatt** (*Fibu Buch.-Blatt*, *Artikel Buch.-Blatt*): the hyphen between object and *Buch.-Blatt* is used in some texts and not in others (see the term rows).
6. Setup pages are "**X Einrichtung**" (*Anlagen Einrichtung*), a few say "X einrichten". One form for all?
7. Report and routine names are "Object – activity" with a dash (*Debitor – Liste*). Keep?

## 2. What the CSV holds

| Category | Rows | What to check |
|---|---|---|
| 2 term | 895 | The text does not use the glossary word for a term in it. Either the text is wrong, or the glossary should allow this word (abbreviations in narrow columns are often fine). |
| 3 one English text, several translations | 295 | The same English text is translated in different ways in different places. Pick one, unless the context needs both. |
| 3 placeholder grammar | 7 | An article or pronoun stands before a placeholder; the word put in (a table or field name) must fit it. |
| 4 same text for different meanings | 58 | Two menu entries, actions or messages with different English texts have the same translation. Mostly fine (the English differs only in form); check the ones shown together. |
| 5 longer than English | 91 | Much longer than the English caption; list columns and report headings are narrow. A shorter form? |
| 5 same as English | 478 | The text is the English one. Right for words such as Status or Budget; otherwise not translated. |
| 6 read: amounts in words on checks | 12 | The words printed on checks for the amount. Must be the correct written form of numbers. |
| 6 read: main menu | 399 | Every main menu entry: the words users see first. |
| 6 read: printed document headings | 36 | Headings printed on documents sent to customers and vendors. |

## 3. Glossary words the texts mostly do not use

For these terms, at least half of the texts containing the English term use another word than the glossary. The glossary or the texts must change; the CSV lists every text (category *2 term*).

| English | Glossary | Texts not using it | Example |
|---|---|---|---|
| Inventory | Lagerbestand | 99 of 132 | Phys. Inventory List → Inventurliste |
| Chargeable | Fakturierbar | 50 of 50 | Not Chargeable (Units) → Nicht abrechenbar (Einheiten) |
| Customer No. | Debitornr. | 44 of 44 | Bill-to Customer No. → Rech. an Deb.-Nr. |
| Vendor No. | Kreditornr. | 44 of 44 | Pay-to Vendor No. → Zahlung an Kred.-Nr. |
| Write-Down | Außerplanmäßige Abschreibung | 22 of 23 | Write-Down → Sonder-AfA |
| Closed | Geschlossen | 21 of 41 | Closed by Currency Code → Geschl. durch Währungscode |
| Item Journal | Artikel Buch.-Blatt | 21 of 21 | Item Journal Templates → Artikel-Buch.-Blattvorlagen |
| Reverse Charge | Steuerschuldnerschaft des Leistungsempfängers | 18 of 18 | Reverse Charge VAT → Umgekehrte Steuerschuldnerschaft |
| Tax Statement | Umsatzsteuer-Voranmeldung | 15 of 15 | Tax Statement Templates → USt.-Voranmeldungsvorlagen |
| Payment Terms | Zahlungsbedingungen | 11 of 17 | Payment Terms Code → Zlg.-Bedingungscode |
| EU 3-Party Trade | Innergem. Dreiecksgeschäft | 8 of 8 | EU 3-Party Trade → EU-Dreiecksgeschäft |
| G/L Register | Buchungsjournal | 5 of 6 | G/L register problems → Probleme in den Sachkontenjournalen |
| Standard Cost | Standardkosten | 3 of 4 | Standard Cost → Einstandspreis (fest) |
| Payment Journal | Zahlungsausgangsbuch.-Blatt | 3 of 3 | Payment Journal → Zahlungsausgangs-Buch.-Blatt |
| Unrealized Tax | Nicht realisierte USt. | 2 of 4 | Unrealized Tax Type → Nicht realisierte Steuerart |
| Cash Receipt Journal | Zahlungseingangsbuch.-Blatt | 2 of 2 | Cash Receipt Journal → Zahlungseingangs-Buch.-Blatt |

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
