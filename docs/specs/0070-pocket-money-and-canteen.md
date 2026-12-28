# 0070. Pocket money and canteen

Status: Adopted for build under Fariz's delegation, 2026-12-26; awaiting his review
Owner: Fariz
Lane: 3
Release: v1.0.0
Epics: EP-58
Modules: canteen, engines/ledger, access, people, audit, cmd/job (`reconcile`), apps/frontend/web
Depends on: 0005 (permissions), 0007 (people), 0009 (audit), 0011 (ledger engine), 0026 (identity cards), 0036 (guardian accounts), 0050 (school copy)
Updated: 2026-12-26

## Objective

A guardian leaves pocket money with the school, sets how much the child may use in a day, and reads what it was used for. A
keeper writes down every rupiah that comes in and goes out. A child buys at a stall without cash, and the school pays each
stall what it is owed. The money stays with the school: Cendekia only keeps the record.

## Evidence and assumptions

- Pesantren keep pocket money because it gets lost or stolen and is spent too fast.
  [Al-Mubarok](https://www.nu.or.id/nasional/mengenal-siske-sakti-sistem-kontrol-keuangan-santri-berbasis-digital-nCqhQ)
  gives both reasons for letting pupils buy at the pesantren shop with a card, and lets guardians read each purchase.
- [Tarbiyatul Ulum](https://pondokpekuwon.com/program-cashless-santri/) sets one limit of Rp15.000 a day for snacks for
  everybody. Religious books, a Qur'an and other things for learning do not count.
- A builder of such a system lists what schools must settle first
  ([Arrazy](https://arrazyinovasi.com/artikel/kantin-pesantren-cashless-santri-beli-makan-tanpa-pegang-uang-tunai-ini-cara-kerjanya)):
  who sets the limit, no negative balance, an account of their own for each cashier, a photo or name on the screen because
  cards are lent, what happens without internet, and what happens to money left over when a pupil leaves.
- Boarding schools abroad work the same way without a card. One keeps
  [a sheet for each boarder](https://www.rgshw.com/_site/Publications/22_23/New-Boarders-Handbook/14-15/) with a housemaster.
  [Abingdon](https://www.abingdon.org.uk/wp-content/uploads/2025/05/Boarding-Handbook/19) runs a house bank and lets parents
  limit what the child may take each week. [Rochester](https://sites.google.com/rochester-college.org.uk/boarding2022-23/day-by-day/safety-and-security/finances)
  recommends a weekly maximum and pays it out at fixed hours.
- Tills look alike. [Moka](https://play.google.com/store/apps/details?id=com.mokapos.android),
  [majoo](https://majoo.id/panduan-pengguna/detail/326), [Loyverse](https://help.loyverse.com/help/make-sales) and
  [Shopify](https://play.google.com/store/apps/details?id=com.shopify.pos) show goods on the left and the order on the right of a
  tablet, with the customer on top and the pay button in the bottom corner. Shopify made the order
  [always visible](https://changelog.shopify.com/posts/shopify-pos-split-screen-home-layout-for-tablet) beside the search to
  save scrolling. On a phone the goods fill the screen and the order opens from a button that shows the sum. Microsoft
  switches to its [compact layout](https://learn.microsoft.com/en-us/dynamics365/commerce/pos-screen-layouts) below 1024 by 768.
- Bank Indonesia's [PBI 10/2025](https://www.bi.go.id/id/publikasi/peraturan/pages/pbi_102025.aspx) took effect on
  31 March 2026. For electronic money, [PADG 32/2025, article 19](https://www.bi.go.id/id/publikasi/peraturan/Documents/PADG-322025-Rev.pdf#page=9)
  sets separate limits on the balance and on incoming transactions in a month. For unregistered users the amounts
  are Rp2.000.000 and Rp20.000.000 respectively. For registered users they are Rp20.000.000 and Rp40.000.000.
  Article 21 requires a PJP licence at Rp1.000.000.000 in float across all closed loops of one issuer. It also covers
  risk management, consumer protection and Bank Indonesia's power to inspect and request information below that threshold.
  BR-003 alone cannot establish an exemption. Counsel must assess the arrangement and identify the issuer before use.
- Assumption: a school keeps pocket money apart from savings (0001), in other hands and with other rules. If wrong: the
  balance moves to `finance`, and the stalls stay.
- Assumption: one bank account of the school receives pocket money. If wrong: each account gets a pot of its own.

## Non-Goals

- Interest, profit share, loans, a negative balance, a fee for keeping money or for a purchase.
- Paying in through a gateway. Spec 0020 does that; a keeper records a transfer by hand until then.
- Money between pupils, or from pocket money to savings or school fees.
- Cash sales at a stall. The stall keeps its own cash.
- Stock and cost price (EP-59). A share of the sales for the school (open question 2).
- A PIN for each purchase, a photo of the child on the cashier's screen, and allergies. The last is health data (0063).
- The pocket money of a pupil in their own student account (0038 FR-007 shows no money there).

## Requirements

### Rules

- FR-001: When the principal or the treasurer saves the rules, canteen shall keep the school's limit for a day, or none, and
  the staff who keep pocket money.
- FR-002: If a member of staff still holds pocket money, then canteen shall refuse to take the task away.
- FR-003: When a guardian sets a limit for their child, or a keeper does it on the guardian's word, canteen shall keep it and
  who set it. The lower of the two limits counts. Zero stops all spending that counts.

### Money in and out

- FR-004: When a keeper records money for one or more pupils, canteen shall raise each balance and the pot that received it:
  the keeper's own cash or the school's bank account. All of them are recorded or none. Only the treasurer records what goes
  through the bank account, because only they read its statement.
- FR-005: When a keeper gives out money, canteen shall ask what it is for: pocket money, which counts for the limit; another
  need, with a note; or money returned to the guardian, with a note.
- FR-006: When a keeper takes cash over from another keeper or from the bank, or brings cash to the bank, canteen shall move
  it between the pots. The bank side is the treasurer's.
- FR-007: If a pupil, a pot or a stall does not have enough, then canteen shall refuse and write nothing.
- FR-008: When somebody finds a wrong record, canteen shall let them ask for a correction with a reason. When another person
  approves it, canteen shall reverse the record.

### Stalls

- FR-009: When the office, the treasurer or the principal saves a stall, canteen shall keep its name, who runs it and its
  cashiers. The menu, with prices and what is for learning, can be changed by the cashiers as well.
- FR-010: When a cashier scans a card or picks a name, canteen shall show the pupil's name, class and what they can spend now,
  and not the balance. A blocked card is refused as blocked.
- FR-011: When a cashier records a purchase, canteen shall take the prices from the menu, check the balance and the limit,
  and add the amount to what the school owes the stall. An amount without a menu item is allowed and counts for the limit. If
  the total is not what the cashier's screen showed, then canteen shall refuse it, because the menu changed.
- FR-012: When a cashier takes a purchase back on the same day, canteen shall return the money to the pupil and the day's
  limit, once.
- FR-013: While the connection is gone, the cashier's screen shall go on with the list it has, keep each purchase on the
  device and send it later. Canteen shall accept a late purchase over the limit and mark it, because the food is gone, but
  never one over the balance. The device keeps no card codes, so without a connection the cashier picks the name.
- FR-014: When the treasurer pays a stall, canteen shall lower what it is owed by the amount paid, from their own cash or the
  bank account.

### Reading

- FR-015: When a keeper opens pocket money, canteen shall show each pupil's balance and limit and the keeper's own pot. The
  treasurer and the principal see every pot, the bank account and what the school owes the stalls.
- FR-016: When the treasurer or the principal opens a month, canteen shall show the balance at the start, each kind of
  movement with its number and sum, the balance at the end, and for each stall what it sold and was paid.
- FR-017: When a pupil leaves the school with money left, canteen shall keep showing them until the balance is zero.
- FR-018: When a guardian opens a child, canteen shall show the balance, what was used today, the limit, and the movements of
  the last 90 days with what was bought.
- FR-019: When somebody reads balances, sales or movements, and on every write, canteen shall record it in the audit log
  without names or notes.

## Business Rules

- BR-001: Every movement is a balanced journal of the ledger engine (0011) in the schema of `canteen`. A record is never
  changed or removed.
- BR-002: Money given out as pocket money and purchases count for the limit of the day in Asia/Jakarta. Items for learning,
  other needs and money returned do not.
- BR-003: The product limits a pupil's balance to Rp10.000.000. All pocket money of a unit
  stays below Rp1.000.000.000. A deposit that would pass either is refused. A return or a correction is not, because it puts
  back money the pupil already had. A foundation with several units adds them up itself.
- BR-004: Nobody approves a correction they asked for. A correction that the balance no longer covers is refused. A purchase
  or its return is not corrected this way: FR-012 covers it. A corrected allowance gives the limit of its day back.
- BR-005: A cash pot belongs to one person. Taking money over is recorded by who receives it, so that nobody can put money
  into somebody else's hands.
- BR-006: A stall run by somebody outside the school takes no pocket money until `canteen.outside_stalls` is on. The flag
  waits for the answer to open question 1.
- BR-007: A cashier sells at their own stall only, and sees only the sales of that stall. A keeper serves every pupil.
- BR-008: The board, Cendekia support, a teacher without a task, another family and another unit get nothing.
- BR-009: A purchase that arrives late is at most 3 days old.

## Quality Requirements

- NFR-001: Two purchases at once never pass the balance or the limit together.
- NFR-002: A repeated request records nothing twice, also when the answer to a purchase got lost and the device sends it
  again as one that waited.
- NFR-003: The nightly reconciliation of 0011 covers these ledgers.

## User Experience

- UX-001: The menu group `Kantin` holds `Uang Saku`, `Kasir`, `Stan` and `Laporan Uang Saku`; each person sees their own.
- UX-002: `Kasir` is laid out as tills are everywhere, so that somebody who sold with another one knows this one. With room for
  two panes the menu is on the left with its search, and the order on the right: the pupil on top, what is in it, and the total
  with the button always in the same corner. The panes scroll by themselves. Without that room the menu fills the page, a bar
  with the number of things and the sum stays in view, and a press on it opens the order. An amount off the menu is a tile
  among the others. After a sale the name, the amount and what is left to spend stay in view until the next one.
- UX-003: Without a connection `Kasir` says so in words, with the number of purchases that wait. A purchase the server
  refused stays in a list with the name, the amount and the reason until the cashier has dealt with it.
- UX-004: In `Uang Saku` several pupils can be chosen and get the same amount, which can be changed for each before saving.
- UX-005: The portal shows the limit of the school next to the guardian's own, and says when a purchase came in late.

## Contract

| Operation                | Method and path                          | Permission                   | Scope |
| ------------------------ | ---------------------------------------- | ---------------------------- | ----- |
| `getPocketRules`         | GET /canteen/rules                       | `canteen.rules.read`         | unit  |
| `setPocketRules`         | PUT /canteen/rules                       | `canteen.rules.update`       | unit  |
| `listPocketMoney`        | GET /canteen/pupils                      | `canteen.pocket.read`        | unit  |
| `getPupilPocketMoney`    | GET /canteen/pupils/{id}                 | `canteen.pocket.read`        | unit  |
| `recordPocketMoney`      | POST /canteen/movements                  | `canteen.pocket.create`      | unit  |
| `moveKeeperCash`         | POST /canteen/transfers                  | `canteen.pocket.create`      | unit  |
| `setPupilLimit`          | PUT /canteen/pupils/{id}/limit           | `canteen.limit.update`       | unit  |
| `listPocketCorrections`  | GET /canteen/corrections                 | `canteen.correction.read`    | unit  |
| `askPocketCorrection`    | POST /canteen/movements/{id}/corrections | `canteen.correction.create`  | unit  |
| `decidePocketCorrection` | POST /canteen/corrections/{id}/decision  | `canteen.correction.approve` | unit  |
| `getPocketMonth`         | GET /canteen/months/{month}              | `canteen.report.read`        | unit  |
| `listStalls`             | GET /canteen/stalls                      | `canteen.stall.read`         | unit  |
| `listCanteenStaff`       | GET /canteen/staff                       | `canteen.stall.update`       | unit  |
| `createStall`            | POST /canteen/stalls                     | `canteen.stall.update`       | unit  |
| `updateStall`            | PUT /canteen/stalls/{id}                 | `canteen.stall.update`       | unit  |
| `setStallMenu`           | PUT /canteen/stalls/{id}/menu            | `canteen.menu.update`        | unit  |
| `payStall`               | POST /canteen/stalls/{id}/payments       | `canteen.payment.create`     | unit  |
| `listStallBuyers`        | GET /canteen/stalls/{id}/buyers          | `canteen.sale.create`        | unit  |
| `findStallBuyer`         | POST /canteen/stalls/{id}/buyers/lookup  | `canteen.sale.create`        | unit  |
| `recordSale`             | POST /canteen/stalls/{id}/sales          | `canteen.sale.create`        | unit  |
| `listStallSales`         | GET /canteen/stalls/{id}/sales           | `canteen.sale.read`          | unit  |
| `refundSale`             | POST /canteen/sales/{id}/refund          | `canteen.sale.create`        | unit  |
| `getChildPocketMoney`    | GET /canteen/family/pocket               | `canteen.pocket.read`        | child |
| `setChildLimit`          | PUT /canteen/family/limit                | `canteen.limit.update`       | child |

`listCanteenStaff` gives only the names of who works at the school, because the treasurer names keepers and cashiers but may
not read the staff records.

Everything is behind the flag `canteen.pocket_money`; a stall run by an outside seller also needs `canteen.outside_stalls`.
Both are off. The guardian's side also needs `access.family_portal`.

| Code                    | Status | Title (shown to users)                                         | When              |
| ----------------------- | ------ | -------------------------------------------------------------- | ----------------- |
| `canteen-off`           | 403    | Uang saku dan kantin belum dibuka untuk sekolah ini            | The flag is off   |
| `keeper-only`           | 403    | Hanya petugas uang saku yang bisa membuka ini                  | FR-001            |
| `keeper-holds-money`    | 409    | Petugas ini masih memegang uang saku                           | FR-002            |
| `balance-short`         | 422    | Saldo tidak cukup                                              | FR-007            |
| `cash-short`            | 422    | Uang yang tercatat tidak cukup                                 | FR-007            |
| `limit-reached`         | 422    | Batas jajan hari ini tidak cukup                               | FR-011            |
| `balance-too-high`      | 422    | Saldo paling banyak Rp10.000.000 per murid                     | BR-003            |
| `pocket-total-too-high` | 422    | Jumlah uang saku di sekolah ini harus di bawah Rp1.000.000.000 | BR-003            |
| `stall-name-taken`      | 409    | Nama stan ini sudah dipakai                                    | FR-009            |
| `stall-outside`         | 422    | Stan yang dikelola pihak luar belum bisa menerima uang saku    | BR-006            |
| `stall-owed-money`      | 409    | Stan ini masih punya uang yang belum dibayarkan                | Archiving a stall |
| `card-blocked`          | 422    | Kartu ini sudah diblokir                                       | FR-010            |
| `sale-returned`         | 409    | Pembelian ini sudah dikembalikan                               | FR-012            |
| `sale-not-today`        | 409    | Pembelian hanya bisa dikembalikan di hari yang sama            | FR-012            |
| `sale-too-old`          | 422    | Pembelian ini lebih dari 3 hari yang lalu                      | BR-009            |
| `correction-open`       | 409    | Koreksi untuk catatan ini sudah diajukan                       | FR-008            |
| `correction-decided`    | 409    | Koreksi ini sudah diputuskan                                   | FR-008            |
| `correction-own`        | 403    | Koreksi harus disetujui orang lain                             | BR-004            |

The ledger engine gains the account kind `pocket_money` (a liability to one student, never negative) and the sources
`canteen.deposit`, `canteen.payout`, `canteen.sale`, `canteen.refund`, `canteen.stall_payment` and `canteen.transfer`. Those
sources touch only pocket money, a staff member's cash, a bank account and what a recipient is owed, and no other source
touches pocket money.

## Data

The ledger tables of 0011 in the schema `canteen`, and `rules`, `keeper`, `spending_limit`, `stall`, `stall_cashier`,
`menu_item`, `movement`, `sale_line` and `correction`. `movement`, `sale_line` and the ledger are append-only. All have
forced row security on the unit of the request; a scope that only reads, such as the board's, gets no row. `cendekia_family`
gets the child's balance, movements and limit through functions that answer for that child only, and writes only the limit.

## Threats

| Threat                                                | Answer                                                                                       |
| ----------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| A cashier takes money from a child who bought nothing | The guardian reads each purchase with its stall and time; the daily limit caps the loss      |
| A child pays with another child's card                | The cashier sees the name and class; a lost card is blocked and refused; the limit caps it   |
| A keeper keeps a deposit without recording it         | The guardian reads the balance the same day                                                  |
| A keeper reverses a deposit and keeps the cash        | Another person has to approve; both stay on record; the keeper's pot shows it                |
| A cashier marks a purchase as late to pass the limit  | Late purchases are marked for the guardian and counted in the month                          |
| A repeated request                                    | One key records once; the same key for something else is refused                             |
| A cashier collects balances of pupils                 | The screen shows what can be spent, capped by the limit, and each read of the list is logged |

## Acceptance criteria

- AC-001 (FR-007, BR-001, NFR-001): property test: after any sequence of movements, corrections and refunds, no pupil, pot or
  stall is negative, and pocket money plus what stalls are owed equals cash plus bank.
- AC-002 (FR-003, FR-005, FR-011, BR-002): the lower limit counts; learning items, needs and returned money do not; a return
  frees the limit; the next day starts at zero.
- AC-003 (NFR-001, NFR-002): two purchases at once end with one refused; a repeated key returns the first purchase; the same
  key with other lines is refused.
- AC-004 (FR-004): a batch with one pupil of another unit, or one over the ceiling, records nothing.
- AC-005 (FR-002, FR-006, BR-005): a keeper with cash stays a keeper; money moves only into the caller's own pot or to the
  bank.
- AC-006 (FR-008, BR-004): nobody approves their own request; a deposit already spent cannot be reversed; one record is
  reversed once.
- AC-007 (FR-010, FR-012, BR-007): another cashier, a blocked card, yesterday's purchase and a second return are refused; a
  cashier never receives a balance.
- AC-008 (FR-013, BR-009): a late purchase over the limit is accepted and marked; over the balance, in the future or older
  than 3 days it is refused.
- AC-009 (FR-014, BR-006): a stall is paid at most what it is owed; an outside stall cannot be made without its flag.
- AC-010 (FR-015 to FR-018, BR-008): each role gets what BR-008 says; a guardian reads their own child only, also as
  `cendekia_family` in the database, and can write nothing but the limit.
- AC-011: the app role cannot update or delete a movement, a sale line or a ledger row; the nightly job finds a difference in
  a damaged ledger.
- AC-012: treasurer, keeper, cashier, guardian and principal finish the journey, from a transfer to a purchase, a return, a
  payment to the stall and a correction, on the live stack at 360 and 1280 px, with one purchase made without a connection.

## Open Questions

1. Is a school's record of pocket money electronic money under the current rules, and may a stall run by an outside seller or by a
   cooperative with its own legal entity take it? Until a lawyer answers, `canteen.outside_stalls` stays off.
2. Does the school keep a share of what a stall sells? Today a stall is paid in full, and the school writes its rent or
   share in its own accounts.
3. How long are purchases of a child kept after they leave? They stay until a retention rule is set (0009).
4. Should pocket money appear in the accounts of the school (0053) by itself? Today the treasurer books the month by hand.
