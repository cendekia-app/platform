# 0071. Cooperative and shop

Status: Adopted for build under Fariz's delegation, 2026-12-26; awaiting his review
Owner: Fariz
Lane: 3
Release: v1.0.0
Epics: EP-59
Modules: coop, engines/ledger, access, people, audit, cmd/job (`reconcile`), apps/frontend/web
Depends on: 0005 (permissions), 0007 (people), 0009 (audit), 0011 (ledger engine), 0036 (guardian accounts), 0050 (school copy), 0070 (pattern)
Updated: 2026-12-26

## Objective

The people who run a school's cooperative know what every member saved, what is on the shelf and where the cash is. A guardian
orders a uniform in the right size and collects it once. At the yearly meeting everybody reads the same books, and the profit
goes to the members by the rules they voted for. The money stays with the cooperative: Cendekia only keeps the record.

## Evidence and assumptions

- Law: [UU 25/1992](https://pasal.id/peraturan/uu/uu-no-25-tahun-1992) governs cooperatives. Its own capital is the entry
  saving (_simpanan pokok_), the regular saving (_simpanan wajib_), reserves and gifts
  ([article 41](https://pasal.id/peraturan/uu/uu-no-25-tahun-1992/pasal-41)). The year's profit (_sisa hasil usaha_, SHU), less a
  reserve, goes to members by their business with the cooperative and to other purposes that the members' meeting decides
  ([article 45](https://pasal.id/peraturan/uu/uu-no-25-tahun-1992/pasal-45)); what capital earns is limited
  ([article 5](https://pasal.id/peraturan/uu/uu-no-25-tahun-1992/pasal-5)). The entry saving is
  [not paid back while somebody is a member](https://www.hukumonline.com/klinik/a/akibat-hukum-kepailitan-koperasi-bagi-anggotanya-lt5c8c65d1037b9/).
- A new law is close. The minister said on 15 December 2026 that parliament's committee agreed on the draft and that it
  [passes in January 2027 at the latest](https://rmol.id/read/2026/12/15/731865/ferry-beberkan-capaian-kemenkop-dari-kopdes-hingga-revisi-uu).
  So the names and percentages of the division are data, not code.
- A school has one of two kinds. A cooperative of teachers and staff is a legal entity. A pupils' cooperative
  [need not be one](https://katadata.co.id/amp/ekonopedia/sejarah-ekonomi/649a199feb9c7/sejarah-koperasi-dan-alasan-kenapa-koperasi-sekolah-tak-berbadan-hukum),
  and membership [ends when the pupil leaves](https://www.bola.com/ragam/read/4712907/pengertian-koperasi-sekolah-ciri-tujuan-landasan-hukum-jenis-usaha-tahap-pendirian-dan-pengelolaannya).
- The same Katadata article reports that Rp7,47 billion of pupils' savings disappeared in Pangandaran: it was put into school
  cooperatives and teachers borrowed it. Savings of pupils (0001) and savings of members therefore never touch here.
- The cooperative of a state high school in Palangka Raya [divided 2021](https://e-journal.upr.ac.id/index.php/edu/article/download/10553/5004)
  into 25% reserve, 35% for loans, 20% for savings, 7,5% officers, 5% employees and 2,5% each for education, social aid and the
  region. The meeting decides each year whether members get cash or an addition to their savings.
  [SMAN 12 Bekasi](http://hanekartika.blogspot.com/2013/01/contoh-laporan-pertanggung-jawaban_25.html) reports to its members
  with the entry, regular and voluntary savings, the shop, and a list of what each member gets.
- Uniforms: getting one is up to the guardian, and a school may not oblige anybody to buy a new one
  ([Permendikbudristek 50/2022](https://www.peraturan.go.id/files/bn893-2022.pdf), articles 12 and 13). Teachers and staff, alone or
  together, may not sell textbooks or uniforms at school
  ([PP 17/2010 article 181](https://pasal.id/peraturan/pp/pp-no-17-tahun-2010/pasal-181)), nor may the school committee
  ([article 198](https://pasal.id/peraturan/pp/pp-no-17-tahun-2010/pasal-198)). A publisher may not sell companion textbooks to a
  school directly ([UU 3/2017 article 63](https://pasal.id/peraturan/uu/uu-no-3-tahun-2017/pasal-63)). Whether a cooperative may is a
  question for a lawyer (open question 1).
- England asks schools for the same and more: few branded items, and
  [second-hand uniforms that every parent can find](https://www.gov.uk/government/publications/cost-of-school-uniforms/cost-of-school-uniforms).
  Uniform shops there and in Australia take [orders by size that parents collect](https://www.uniformshop.net.au/features.html).
- Assumption: the financial year is the calendar year. If wrong: the last day of the year becomes a rule.
- Assumption: a cooperative belongs to one unit. One for a whole foundation runs in the unit of its office.

## Non-Goals

- Loans, interest, instalments, a fee for a late saving, and selling on credit.
- Moving a pupil's savings (0001) or pocket money (0070) into the cooperative.
- Goods on consignment, a barcode scanner, a member's price, and paying in the shop with pocket money. A stall of 0070 takes
  pocket money.
- Paying through a gateway (0020). Income tax and the official annual report of the ministry.
- Votes at the members' meeting.

## Requirements

### Who does what

- FR-001: When the principal saves the rules, coop shall keep the usual entry and regular saving, the officers and the
  supervisors. Nobody is both. Somebody who still holds cash of the cooperative stays an officer.
- FR-002: When an officer adds a member of staff or a pupil, coop shall give them the next member number. A pupil needs the
  day on which the guardian agreed.
- FR-003: When a member leaves, coop shall pay back all their savings at once and end the membership. The record stays.

### Money

- FR-004: When an officer records savings for one or more members, coop shall raise the entry, the regular or the voluntary
  saving of each, and the cash of the officer or the bank account. All of them are recorded or none.
- FR-005: When a member takes money out, coop shall lower their voluntary saving only.
- FR-006: When an officer records an expense or other income, coop shall keep what it was for and change the result of the year.
- FR-007: When an officer takes cash over from a colleague, or moves it from or to the bank, coop shall move it between pots.
- FR-008: If a saving, a pot, a fund or a shelf does not have enough, then coop shall refuse and write nothing.
- FR-009: When an officer finds a wrong record of money, coop shall let them ask for a correction, and reverse it once a
  supervisor or the principal approves. Goods that came in can be corrected until one of them moved again.

### Shop

- FR-010: When an officer saves a product, coop shall keep its kind (general, uniform or textbook), its size guide and a price
  for each size.
- FR-011: When goods come in, coop shall add them to the shelf at what they cost and lower the pot that paid.
- FR-012: When an officer counts the shelf, coop shall set the number, keep the reason, and book the difference at cost. Gifts
  and second-hand clothes come in this way and cost nothing.
- FR-013: When an officer sells, coop shall take the prices it knows, check the shelf, and keep who bought: a member, a pupil or
  nobody. If the total is not what the screen showed, then coop shall refuse it.
- FR-014: When something comes back, coop shall return the money of those pieces, once. An exchange for another size is a return
  and a sale in one step, and says what is left to pay.
- FR-015: When a guardian orders for their child, coop shall keep the sizes and the prices of that moment. The officer marks the
  order as ready, and it ends as a sale. A guardian can cancel until it is ready, and an officer with a reason. An order sent
  again after a lost answer is the same order.
- FR-016: When an officer opens the orders, coop shall add up for each size what is ordered and what is missing on the shelf.

### Profit

- FR-017: When somebody of the cooperative opens a year, coop shall show sales, cost of goods, differences found by counting,
  other income, expenses and the result, and what the cooperative has and owes at the end.
- FR-018: When an officer prepares the division of last year, coop shall take the parts the meeting decided, in tenths of a
  percent that add up to 100, and work out what each member gets for savings and for purchases.
- FR-019: When a supervisor or the principal approves the version read with the day of the meeting, coop shall add each member's part to
  their voluntary saving and the rest to the named funds.
- FR-020: When an officer uses a fund, coop shall lower it and keep what for.

### Reading

- FR-021: Officers, supervisors and the principal read all of it. A member of staff reads their own savings, purchases and
  shares. A guardian reads those of their child.
- FR-022: On every read of members and every write, coop shall record it in the audit log without names, notes or reasons.

## Business Rules

- BR-001: Every movement of money is a balanced journal of the ledger engine (0011) in the schema of `coop`. Records of money
  and goods are never changed or removed.
- BR-002: Savings of members and the savings of pupils (0001) are different accounts in different ledgers. No operation moves
  money between them.
- BR-003: Goods leave the shelf at the average cost of what lies there, in whole rupiah. The last piece takes what is left, so an
  empty shelf is worth nothing.
- BR-004: The profit to divide is what was earned until 31 December and not divided yet. A loss is not divided and lowers the
  profit of the next year.
- BR-005: The part for savings goes by what each member had saved on 31 December. The part for purchases goes by what each
  member bought in the year, less returns. Only people who are members on the day of the approval take part.
- BR-006: Every rupiah of the profit is given out. What rounding leaves goes to the largest remainders.
- BR-007: Nobody approves what they asked for or prepared.
- BR-008: Uniforms and textbooks stay closed until `coop.school_goods` is on, which waits for the answer to open question 1.
  Wherever a guardian sees them, the screen says that they may be bought anywhere.
- BR-009: The board, Cendekia support, staff without a task, another family and another unit get nothing.

## Quality Requirements

- NFR-001: Two sales at once never sell the same last piece, and a repeated request records nothing twice.
- NFR-002: The nightly reconciliation of 0011 covers this ledger, and the value of the shelf equals its account.

## User Experience

- UX-001: Everybody who works at the school finds one page, `Koperasi`. An officer gets the tabs `Toko`, `Anggota`, `Barang`,
  `Kas` and `Hasil usaha`, a supervisor and the principal the same without the till, and a member without a task their own
  savings. Five entries in the menu of every teacher would be noise for the two or three people who need them.
- UX-002: `Toko` works like `Kasir` (0070): products as large targets, sizes after a press, then who buys, then one press.
- UX-003: In `Anggota` several members can be chosen and get the same saving. A filter shows who has not paid this month.
- UX-004: The division shows the sum of each part next to its percentage while it is typed, and each member's share before it is
  sent. It prints as the list for the meeting.
- UX-005: The portal shows an order with one status in words: `Dipesan`, `Siap diambil`, `Sudah diambil`, `Dibatalkan`.

## Contract

| Operation              | Method and path                         | Permission                | Scope |
| ---------------------- | --------------------------------------- | ------------------------- | ----- |
| `getCoopRules`         | GET /coop/rules                         | `coop.rules.read`         | unit  |
| `setCoopRules`         | PUT /coop/rules                         | `coop.rules.update`       | unit  |
| `listCoopStaff`        | GET /coop/staff                         | `coop.rules.update`       | unit  |
| `getMyCoop`            | GET /coop/me                            | `coop.mine.read`          | unit  |
| `listCoopMembers`      | GET /coop/members                       | `coop.book.read`          | unit  |
| `getCoopMember`        | GET /coop/members/{id}                  | `coop.book.read`          | unit  |
| `listCoopPeople`       | GET /coop/people                        | `coop.sale.create`        | unit  |
| `addCoopMember`        | POST /coop/members                      | `coop.member.update`      | unit  |
| `endCoopMembership`    | POST /coop/members/{id}/leaving         | `coop.member.update`      | unit  |
| `recordCoopSavings`    | POST /coop/savings                      | `coop.money.create`       | unit  |
| `getCoopCash`          | GET /coop/cash                          | `coop.book.read`          | unit  |
| `recordCoopMoney`      | POST /coop/money                        | `coop.money.create`       | unit  |
| `listCoopCorrections`  | GET /coop/corrections                   | `coop.book.read`          | unit  |
| `askCoopCorrection`    | POST /coop/movements/{id}/corrections   | `coop.correction.create`  | unit  |
| `decideCoopCorrection` | POST /coop/corrections/{id}/decision    | `coop.correction.approve` | unit  |
| `listCoopProducts`     | GET /coop/products                      | `coop.book.read`          | unit  |
| `createCoopProduct`    | POST /coop/products                     | `coop.stock.update`       | unit  |
| `updateCoopProduct`    | PUT /coop/products/{id}                 | `coop.stock.update`       | unit  |
| `receiveCoopGoods`     | POST /coop/goods                        | `coop.stock.update`       | unit  |
| `countCoopGoods`       | POST /coop/counts                       | `coop.stock.update`       | unit  |
| `listCoopSales`        | GET /coop/sales                         | `coop.book.read`          | unit  |
| `recordCoopSale`       | POST /coop/sales                        | `coop.sale.create`        | unit  |
| `returnCoopSale`       | POST /coop/sales/{id}/return            | `coop.sale.create`        | unit  |
| `listCoopOrders`       | GET /coop/orders                        | `coop.book.read`          | unit  |
| `changeCoopOrder`      | POST /coop/orders/{id}/status           | `coop.order.update`       | unit  |
| `getCoopYear`          | GET /coop/years/{year}                  | `coop.book.read`          | unit  |
| `prepareCoopProfit`    | PUT /coop/years/{year}/profit           | `coop.profit.create`      | unit  |
| `approveCoopProfit`    | POST /coop/years/{year}/profit/approval | `coop.profit.approve`     | unit  |
| `getChildCoop`         | GET /coop/family                        | `coop.shop.read`          | child |
| `orderForChild`        | POST /coop/family/orders                | `coop.order.create`       | child |
| `cancelChildOrder`     | DELETE /coop/family/orders/{id}         | `coop.order.create`       | child |

Everything is behind the flag `coop.cooperative`; uniforms and textbooks also need `coop.school_goods`. Both are off. The
guardian's side also needs `access.family_portal`.

| Code                  | Status | Title (shown to users)                                      | When                           |
| --------------------- | ------ | ----------------------------------------------------------- | ------------------------------ |
| `coop-off`            | 403    | Koperasi belum dibuka untuk sekolah ini                     | The flag is off                |
| `coop-task-only`      | 403    | Hanya pengurus dan pengawas koperasi yang bisa membuka ini  | FR-021                         |
| `officer-only`        | 403    | Hanya pengurus koperasi yang bisa mencatat                  | A supervisor writes            |
| `officer-holds-money` | 409    | Pengurus ini masih memegang uang koperasi                   | FR-001                         |
| `already-member`      | 409    | Orang ini sudah menjadi anggota                             | FR-002                         |
| `savings-short`       | 422    | Simpanannya tidak cukup                                     | FR-008                         |
| `cash-short`          | 422    | Uang yang tercatat tidak cukup                              | FR-008                         |
| `stock-short`         | 422    | Stoknya tidak cukup                                         | FR-008                         |
| `stock-left`          | 409    | Barang ini masih ada di rak. Hitung stoknya sampai nol dulu | Taking away a size with pieces |
| `price-changed`       | 409    | Harganya sudah berubah                                      | FR-013                         |
| `product-name-taken`  | 409    | Nama barang ini sudah dipakai                               | FR-010                         |
| `school-goods-off`    | 422    | Seragam dan buku pelajaran belum bisa dijual di sini        | BR-008                         |
| `already-returned`    | 409    | Barang ini sudah dikembalikan                               | FR-014                         |
| `order-changed`       | 409    | Status pesanan ini sudah berubah                            | FR-015                         |
| `too-many-orders`     | 409    | Selesaikan dulu pesanan yang ada                            | More than 5 open orders        |
| `correction-open`     | 409    | Koreksi untuk catatan ini sudah diajukan                    | FR-009                         |
| `correction-decided`  | 409    | Koreksi ini sudah diputuskan                                | FR-009                         |
| `own-request`         | 403    | Orang lain yang harus menyetujui                            | BR-007                         |
| `year-open`           | 409    | Yang bisa dibagi hanya hasil usaha tahun lalu               | FR-018                         |
| `nothing-to-divide`   | 409    | Tidak ada hasil usaha yang bisa dibagi                      | BR-004                         |
| `nobody-to-share`     | 422    | Belum ada anggota yang berhak atas salah satu bagian        | A part without a base          |
| `profit-divided`      | 409    | Hasil usaha tahun ini sudah dibagi                          | FR-019                         |
| `profit-changed`      | 409    | Pembagian berubah. Buka lagi dan baca versi terbaru.        | FR-019                         |

The ledger engine gains the account kinds `coop_entry`, `coop_regular` and `coop_voluntary` (what a member saved), `coop_fund`,
`coop_stock` (an asset) and `coop_result`, which alone may be negative, the holder kind `member`, and the sources `coop.saving`,
`coop.withdrawal`, `coop.leaving`, `coop.goods`, `coop.sale`, `coop.return`, `coop.count`, `coop.expense`, `coop.income`,
`coop.profit`, `coop.fund_use` and `coop.transfer`. No other source touches the new kinds.

## Data

The ledger tables of 0011 in the schema `coop`, and `rules`, `task` (officers and supervisors), `member`, `product`, `variant`,
`movement`, `movement_line` (what was sold or came back), `stock_move`, `customer_order`, `order_line`, `correction`, `profit`,
`profit_part` and `profit_share`. `movement`, `movement_line`, `stock_move` and the ledger are append-only. All have forced row
security on the unit of the request. `cendekia_family` reads through functions that answer for its own child, and writes only an
order.

## Threats

| Threat                                                | Answer                                                                                      |
| ----------------------------------------------------- | ------------------------------------------------------------------------------------------- |
| Savings of pupils end up in the cooperative as a loan | Other ledger, no operation between them, no loans at all                                    |
| An officer keeps a saving without recording it        | The member and the guardian read their balance; the cash pot is personal                    |
| An officer sells goods past the books                 | Counting shows the missing pieces; the difference lowers the result where everybody sees it |
| An officer hides a loss with a count                  | Each count keeps who, when and why, and the year shows the sum of all differences           |
| An officer divides the profit in their own favour     | A supervisor or the principal approves; each member reads their share; parts add up to 100  |
| A guardian feels forced to buy a uniform here         | The flag is off; the screen says it may be bought anywhere; nothing links it to admission   |
| A guardian orders for or reads about another child    | The child comes from the session; the database role answers for that child only             |
| A repeated request                                    | One key records once; the same key for something else is refused                            |

## Acceptance criteria

- AC-001 (FR-008, BR-001, BR-003, NFR-001): property test: after any sequence, cash, bank and shelf equal savings, funds and
  result; no saving, pot, fund or shelf is negative; an empty shelf is worth nothing.
- AC-002 (FR-018, BR-005, BR-006): property test: the shares add up to the profit to the rupiah, nobody gets less than zero, and
  more savings or purchases never give less.
- AC-003 (FR-001, FR-002, FR-003): nobody is officer and supervisor; an officer with cash stays; a pupil needs the guardian's
  agreement; a member who leaves gets everything back and can join again with a new number.
- AC-004 (FR-004, FR-005): a batch with one stranger records nothing; the entry and regular saving cannot be taken out.
- AC-005 (FR-009, BR-007): nobody approves their own request; goods that moved again are not corrected.
- AC-006 (FR-012 to FR-014): the last piece is sold once; a return gives the cost back to the shelf; an exchange moves only the
  difference in money; a piece comes back once.
- AC-007 (FR-015, FR-016): an order keeps its price; the list says what is missing for each size; a ready order is not cancelled by
  the guardian.
- AC-008 (FR-017 to FR-019, BR-004): a loss is not divided; a profit is divided once; a member who left before the approval makes
  the calculation change.
- AC-009 (FR-021, BR-009): each role gets what BR-009 says; a guardian reads and orders for their own child only, also as
  `cendekia_family` in the database.
- AC-010 (BR-008): without `coop.school_goods` no uniform can be saved, sold, shown or ordered.
- AC-011 (NFR-002): the app role cannot change a movement or a stock record; the nightly job finds a damaged ledger.
- AC-012: principal, officer, supervisor, a member of staff and a guardian finish the journey, from the first saving and goods
  coming in to an order, a sale, an exchange, a correction and the division of the profit, on the live stack at 360 and 1280 px.

## Open Questions

1. May a cooperative sell uniforms and textbooks at a school, given PP 17/2010 articles 181 and 198, and does the answer differ for
   a private school and for a pupils' cooperative? Until a lawyer answers, `coop.school_goods` stays off.
2. May pupils be members with savings of their own, as UU 25/1992 article 18 asks for the capacity to act in law? The guardian's
   agreement is recorded either way.
3. What does the new cooperative law change in reserves and in the division? Read it when it is published.
