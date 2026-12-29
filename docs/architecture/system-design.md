# System design

Status: Draft
Owner: Fariz
Updated: 21 December 2026

This is the picture of the whole system: who uses it, what runs where, how requests and money move, and how records
change state. Feature specs in [docs/specs](../specs/README.md) hold the exact contracts; when a diagram here and a
spec disagree, the spec wins and this document gets fixed. The government systems, payment rails and regulations
around Cendekia are in [external-systems.md](external-systems.md); the table-level model is in
[data-model.md](data-model.md).

Diagrams are Mermaid, so they render on GitHub and change in the same pull request as the code.

## Contents

1. [Context](#1-context)
2. [Containers](#2-containers)
3. [Inside the backend](#3-inside-the-backend)
4. [Use cases](#4-use-cases)
5. [Request pipeline](#5-request-pipeline)
6. [Sequences](#6-sequences)
7. [Activities](#7-activities)
8. [State machines](#8-state-machines)
9. [Conceptual data model](#9-conceptual-data-model)
10. [Deployment](#10-deployment)
11. [Quality attributes and how the design meets them](#11-quality-attributes-and-how-the-design-meets-them)

## 1. Context

A _yayasan_ (foundation) runs one or more units (a TK, SD, SMP, SMA, SMK, madrasah or pesantren). Staff of each unit
work in the web app; the foundation board reads across its units; guardians approve deductions from their child's
savings; the Cendekia team runs the console. Government systems have no write API, so Cendekia exchanges files with
them and matches their identifiers.

```mermaid
flowchart LR
    subgraph School["Unit (school) staff"]
        OP[Operator]
        TR[Treasurer / bendahara]
        TL[Teller]
        HT[Homeroom teacher / wali kelas]
        PR[Principal / kepala sekolah]
    end
    FB[Foundation board / pengurus yayasan]
    GD[Guardian / orang tua or wali]
    CS[Cendekia console staff]

    C((Cendekia))

    OP & TR & TL & HT & PR -->|web app| C
    FB -->|web app, foundation view| C
    GD -->|PIN at the desk; later the mobile app| C
    CS -->|internal console| C

    C -->|sign-in delegated| CLK[Clerk]
    C -->|email| EM[Email provider]
    C -->|files, backups| R2[(Cloudflare R2)]
    DAP[Dapodik / EMIS exports] -->|spreadsheet import| C
    C -->|spreadsheet export| DAPX[Dapodik, ARKAS, auditors]
    C -.->|v0.3.0: virtual accounts, QRIS| PAY[Payment gateway and banks]
```

Pilot scope (v0.1.0–v0.2.0) is student savings for one foundation: everything above except the payment gateway and
the guardian app.

## 2. Containers

One Go image with three binaries, two React apps, one Postgres database with a schema per module. Async work never
polls the database from the API (ADR 0010).

```mermaid
flowchart TB
    subgraph Browser
        WEB[Web app<br/>Vite, React, TanStack]
        ADM[Console<br/>Vite, React]
    end
    subgraph Cloudflare
        CDN[Static hosting, DNS, WAF]
        ACC[Access: console only]
    end
    subgraph GCP["Google Cloud, asia-southeast1"]
        API[api: Cloud Run service<br/>HTTP API, every module]
        WRK[worker: outbox relay<br/>FOR UPDATE SKIP LOCKED]
        JOB[job: Cloud Run Jobs<br/>migrate, backup, reconcile, restore-drill]
        TSK[Cloud Tasks]
        SCH[Cloud Scheduler]
        SEC[Secret Manager]
    end
    NEON[(Neon Postgres, Singapore<br/>schema per module, RLS per unit)]
    R2[(R2: uploads, exports, backups)]
    CLK[Clerk]
    OBS[Grafana Cloud<br/>logs, traces, metrics]

    WEB --> CDN --> API
    ADM --> ACC --> API
    API -->|pgx, cendekia_app role| NEON
    API -->|presigned URLs| R2
    API -->|verify session JWT| CLK
    API -->|enqueue| TSK -->|OIDC push| API
    SCH --> JOB --> NEON
    JOB --> R2
    WRK --> NEON
    API & WRK & JOB -.-> OBS
    SEC -.->|env| API & WRK & JOB
```

## 3. Inside the backend

### 3.1 Module dependencies (Pilot)

Each module owns one schema and talks to others only through `contract.go` (synchronous Go calls inside the same
transaction) or `events.go` (outbox events, delivered at least once). Solid arrows between modules show selected `Requires` entries.
See each [module manifest](../../apps/backend/modules) for the full list. Dotted arrows show event delivery.

A handler that fails does not block its module's outbox for good. The relay counts failures per (event, handler) in the
module's `outbox_failure` table and retries after a backoff (one second, doubling to ten minutes). An error a handler
marks with `event.Poison` is dead-lettered at once; any other error only after `Relay.MaxAttempts` (10) failures and
an hour of failing, so an outage never dead-letters events. A dead letter keeps the handler, event ID, name, unit and
error class, never the payload, and is logged at error level. Once an event has a dead letter, the other handlers
still get it, but the order in which one handler sees its events is no longer guaranteed. A dead letter is replayed by
hand ([runbook](../runbooks/replay-a-dead-lettered-event.md)). An outbox that cannot be
read does not hold up the other modules: the pass goes on and reports the error at its end.

```mermaid
flowchart LR
    subgraph Kernel
        K1[tenancy]:::k
        K2[db]:::k
        K3[event / outbox]:::k
        K4[flag]:::k
        K5[value]:::k
    end
    AUTH[auth] --> ACCESS[access]
    ORG[org] --> ACCESS
    AUD[audit] --> ACCESS & ORG
    ENT[entitlement] --> ORG & AUD
    PEOPLE[people] --> ORG & ENT & SET[setting]
    ROSTER[roster] --> ORG & PEOPLE
    IMP[importer] --> ORG
    DOC[document] --> ORG
    FIN[finance] --> ACCESS & PEOPLE & ROSTER & SET & DOC & ENT & AUD
    FIN --> LED[[engines/ledger]]
    BILL[billing] --> FIN & IMP & ENT
    PRIV[privacy] --> PEOPLE & DOC
    NOTIFY[notify] --> AUTH & PEOPLE

    PEOPLE -. events .-> ROSTER
    ROSTER -. events .-> ACCESS
    ROSTER -. events .-> FIN
    ENT -. events .-> FIN

    classDef k fill:#eee,stroke:#999
```

Modules that call the audit contract declare `audit` in `Requires` and record the audit entry in the write transaction.

### 3.2 Layers in one module

```mermaid
flowchart TB
    HTTP[adapters/http<br/>Huma operations, request and response types] --> APP
    MSG[adapters/messaging<br/>event handlers, event.Once] --> APP
    APP[application<br/>use cases, ports] --> DOM[domain<br/>entities, rules, no I/O]
    PG[adapters/postgres<br/>sqlc queries, implements ports] -.implements.-> APP
    CON[contract.go<br/>what other modules may call] --> APP
    EVT[events.go<br/>payloads other modules may consume]
    APP --> EVT
```

The rule `modcheck` enforces: nothing outside a module imports its `internal/`, and `domain` imports no adapter.

## 4. Use cases

### 4.1 Unit staff

```mermaid
flowchart LR
    HT([Homeroom teacher])
    TL([Teller])
    TR([Treasurer])
    PR([Principal])
    OP([Operator])

    subgraph Savings
        UC1(Record a class's collective deposit)
        UC2(Submit the day's cash for handover)
        UC3(Blind-count a handover)
        UC4(Request a deduction or withdrawal)
        UC5(Pay out an approved withdrawal)
        UC6(Resolve a disputed handover)
        UC7(Count the safe and close the day)
        UC8(Transfer cash between safe and bank)
        UC9(Approve a deduction purpose)
        UC10(Freeze or close an account)
        UC11(Read weekly report and reconciliation)
    end
    subgraph People and structure
        UC12(Import students and guardians)
        UC13(Set up school year, classes, homerooms)
        UC14(Invite staff and assign roles)
        UC15(Change settings and numbering)
    end

    HT --- UC1 & UC2
    TL --- UC3 & UC4 & UC5
    TR --- UC6 & UC7 & UC8 & UC10 & UC11
    PR --- UC9 & UC10 & UC11 & UC15
    OP --- UC12 & UC13 & UC14 & UC15
```

### 4.2 Foundation, guardians and the Cendekia team

```mermaid
flowchart LR
    FB([Foundation board])
    GD([Guardian])
    CS([Console staff])

    UC20(See balances and reconciliation across units)
    UC21(Receive the monthly client report)
    UC22(Approve a deduction with a PIN at the desk)
    UC23(Ask to see, correct or delete a child's data)
    UC24(Give or withdraw consent)
    UC25(Create a foundation and its units)
    UC26(Activate modules under an agreement)
    UC27(Open time-boxed support access)
    UC28(Record Pilot activation evidence)
    UC29(Toggle feature flags)

    FB --- UC20 & UC21
    GD --- UC22 & UC23 & UC24
    CS --- UC25 & UC26 & UC27 & UC28 & UC29
```

Who may do what is the permission matrix in [spec 0005](../specs/0005-roles-and-permissions.md); these diagrams name
the main goals only.

## 5. Request pipeline

Every authenticated request passes the same gates, in this order, before a use case runs. Failing a gate returns the
problem code shown.

```mermaid
flowchart TB
    R[HTTPS request] --> A{Clerk session JWT valid?}
    A -- no --> E401[401 unauthorized]
    A -- yes --> S[auth: map Clerk user to AccountID]
    S --> U{X-Unit-ID is a unit<br/>the account belongs to?}
    U -- no --> E403a[403 no-membership]
    U -- yes --> M{module active for the unit?}
    M -- no --> E403b[403 module-not-active / module-read-only]
    M -- yes --> P{role grants the permission?}
    P -- no --> E403c[403 forbidden]
    P -- yes --> I{write with Idempotency-Key<br/>seen before?}
    I -- same body --> RP[replay stored response<br/>Idempotent-Replayed: true]
    I -- different body --> E422[422 idempotency-key-reused]
    I -- new --> T[db.InTenantBatch:<br/>SET LOCAL app.unit, app.subject]
    T --> UC[use case + RLS-scoped queries]
    UC --> W[same transaction: audit entry + outbox events]
    W --> C[commit, respond]
```

Another unit's record is invisible under RLS, so it answers 404, never 403.

## 6. Sequences

These sequences show the target flows. Check the [module contracts](../../apps/backend/modules) for available operations.
For example, [import validation and commit](../specs/0008-import-and-export.md) are specified but the importer has no generated HTTP contract yet.

### 6.1 Invitation and first sign-in

```mermaid
sequenceDiagram
    actor OP as Operator
    participant WEB as Web app
    participant API as api (auth, access)
    participant CLK as Clerk
    participant OB as Outbox / worker
    participant NT as notify
    actor ST as New staff member

    OP->>WEB: invite email + role
    WEB->>API: POST /api/v1/auth/invitations (Idempotency-Key)
    API->>CLK: create invitation
    API->>API: insert invitation (pending), membership offer, audit, outbox auth.invitation_sent
    API-->>WEB: 201
    OB->>NT: auth.invitation_sent
    NT->>ST: email with Clerk sign-up link
    ST->>CLK: sign up / sign in
    ST->>WEB: open app
    WEB->>API: POST /api/v1/auth/invitations/accept (Clerk JWT, Idempotency-Key)
    API->>API: map Clerk user to AccountID, accept invitation, activate membership
    WEB->>API: GET /api/v1/auth/me (Clerk JWT)
    API-->>WEB: account, units, roles
```

### 6.2 Collective deposit

A homeroom teacher collects coins and notes from the class in the morning and enters one deposit with a line per
student. The money stays in the teacher's custody until handover.

```mermaid
sequenceDiagram
    actor HT as Homeroom teacher
    participant WEB as Web app
    participant FIN as finance
    participant RS as roster (contract)
    participant SET as setting (contract)
    participant LED as engines/ledger
    participant DB as Postgres

    HT->>WEB: amounts per student
    WEB->>FIN: POST /api/v1/finance/savings/deposits/collective (Idempotency-Key)
    FIN->>RS: students enrolled in my homeroom class today?
    FIN->>FIN: accounts active, amounts within limit, business date open (PostingCalendar)
    FIN->>SET: Next(finance.receipt)
    FIN->>LED: Post(journal: Dr custody_cash[teacher], Cr savings[student] per line)
    LED->>DB: insert journal + postings (append-only, sums to zero)
    FIN->>DB: deposit, lines, audit, outbox finance.deposit_created
    DB-->>FIN: commit
    FIN-->>WEB: 201 receipt number, lines with depositLineId
    Note over WEB,FIN: A retry with the same key returns the same receipt
```

### 6.3 Handover with a blind count

```mermaid
sequenceDiagram
    actor HT as Homeroom teacher
    actor TL as Teller
    actor TR as Treasurer
    participant FIN as finance
    participant LED as engines/ledger

    HT->>FIN: submit handover (custody account, business date)
    FIN->>FIN: expected = custody balance, handover open
    TL->>FIN: counted amount (expected hidden from teller)
    alt counted = expected
        FIN->>LED: Dr custody_cash[safe], Cr custody_cash[teacher]
        FIN-->>TL: closed
    else differs
        FIN-->>TL: disputed (second count allowed)
        TR->>FIN: resolve: correct a deposit line, or accept a shortage or surplus
        FIN->>LED: correction journal / Dr staff_receivable or Cr suspense
        FIN-->>TR: closed_short or closed_over
    end
    FIN->>FIN: outbox finance.handover_closed / handover_disputed
```

### 6.4 Deduction with guardian approval

```mermaid
sequenceDiagram
    actor TL as Teller
    actor GD as Guardian
    participant FIN as finance
    participant PPL as people (contract)
    participant LED as engines/ledger

    TL->>FIN: debit request (student, purpose, amount)
    FIN->>FIN: purpose active, balance enough, within finance.deduction_max_amount
    FIN-->>TL: pending_approval
    GD->>TL: types 6-digit PIN on the desk device
    TL->>FIN: approve with PIN
    FIN->>PPL: VerifyGuardianPIN(guardian, student, pin)
    alt PIN correct
        FIN->>LED: Dr savings[student], Cr purpose payable
        FIN-->>TL: approved
    else wrong
        PPL-->>FIN: wrong (5th failure locks for 30 minutes)
        FIN-->>TL: rejected, tries left
    end
    Note over FIN: Unapproved requests expire after finance.deduction_expiry_days
```

### 6.5 Day close

```mermaid
sequenceDiagram
    actor TR as Treasurer
    participant FIN as finance
    participant SET as setting
    participant LED as engines/ledger
    participant OB as worker
    participant NT as notify

    TR->>FIN: count safe by denomination
    FIN->>FIN: expected = safe balance + open custody, then compare
    alt difference
        FIN->>LED: Dr staff_receivable or suspense / Cr custody_cash[safe]
        FIN->>FIN: cash_difference recorded
    end
    TR->>FIN: lock the day
    FIN->>SET: Next(finance.day_close_report)
    FIN->>FIN: posting_calendar.locked_through = business date
    FIN->>FIN: outbox finance.day_closed
    OB->>NT: finance.day_closed
    NT->>NT: email principal and treasurer
```

### 6.6 Import: validate, then commit

```mermaid
sequenceDiagram
    actor OP as Operator
    participant WEB as Web app
    participant IMP as importer
    participant R2 as R2
    participant TSK as Cloud Tasks
    participant PPL as people, roster

    OP->>WEB: choose spreadsheet
    WEB->>IMP: POST upload intent (purpose importer.import)
    IMP-->>WEB: presigned PUT URL
    WEB->>R2: PUT file (5 MiB max)
    WEB->>IMP: POST /api/v1/importer/imports
    IMP->>TSK: enqueue validate
    IMP-->>WEB: 202 import (validating)
    TSK->>IMP: validate rows: formats, NISN/NIK checks, duplicates
    IMP->>IMP: ready or has_errors (rejected rows downloadable, masked)
    OP->>IMP: POST .../commit
    IMP->>TSK: enqueue commit
    TSK->>PPL: create students, guardians, enrolments in batches
    IMP->>IMP: committed, outbox importer.import_committed
```

### 6.7 Outbox delivery

```mermaid
sequenceDiagram
    participant UC as Use case
    participant DB as Postgres
    participant WRK as worker
    participant H as Handler (other module)

    UC->>DB: business rows + outbox row in one transaction
    loop every second while running
        WRK->>DB: claim batch FOR UPDATE SKIP LOCKED
        WRK->>H: dispatch in the event's unit scope
        H->>DB: event.Once(handler, event id) + effects
        WRK->>DB: mark delivered, or retry with backoff
    end
```

## 7. Activities

### 7.1 Pilot onboarding

```mermaid
flowchart TB
    A([Agreement signed]) --> B[Console: create foundation and units<br/>NPSN or NSM checked]
    B --> C[Console: activate savings under the agreement]
    C --> D[Record the regional rules check]
    D --> E[Operator: school year, classes, homerooms]
    E --> F[Operator: import students and guardians]
    F --> G{Completeness meets the bar?}
    G -- no --> F
    G -- yes --> H[Invite staff, assign roles]
    H --> I[Training with synthetic data]
    I --> J[Open accounts; guardians set PINs]
    J --> K[Record activation evidence]
    K --> L([First live deposit])
```

### 7.2 A school day of savings cash

```mermaid
flowchart TB
    subgraph Homeroom teacher
        A[Collect cash from students] --> B[Enter collective deposit]
        B --> C[Submit handover]
    end
    subgraph Teller
        C --> D[Blind count]
        D --> E{Matches?}
        E -- yes --> F[Cash into the safe]
        H[Deductions and withdrawals at the desk] --> F
    end
    subgraph Treasurer
        E -- no --> G[Resolve dispute]
        G --> F
        F --> I[Count safe by denomination]
        I --> J{Difference?}
        J -- yes --> K[Record shortage or surplus]
        J -- no --> L[Lock the day]
        K --> L
        L --> M[Weekly: move surplus cash to the bank]
    end
```

## 8. State machines

### 8.1 Invitation (spec 0003)

```mermaid
stateDiagram-v2
    [*] --> pending: sent
    pending --> accepted: first sign-in with the invited email
    pending --> revoked: operator revokes
    pending --> expired: past expiry
    accepted --> [*]
    revoked --> [*]
    expired --> [*]
```

### 8.2 Student status (spec 0007)

```mermaid
stateDiagram-v2
    [*] --> active: created or imported
    active --> transferred_out: transfer accepted by the receiving unit
    active --> graduated: year rollover
    active --> withdrawn: leaves the school
    transferred_out --> [*]
    graduated --> [*]
    withdrawn --> [*]
```

### 8.3 Handover (spec 0012)

```mermaid
stateDiagram-v2
    [*] --> open: submitted
    open --> closed: count matches
    open --> disputed: count differs
    open --> cancelled: holder cancels before a count
    disputed --> closed: corrected and recounted
    disputed --> closed_short: shortage accepted
    disputed --> closed_over: surplus accepted
    closed --> [*]
    closed_short --> [*]
    closed_over --> [*]
    cancelled --> [*]
```

### 8.4 Debit request (spec 0013)

```mermaid
stateDiagram-v2
    [*] --> pending_approval: requested
    pending_approval --> approved: guardian PIN or approver
    pending_approval --> declined: guardian or approver declines
    pending_approval --> expired: past deduction_expiry_days
    pending_approval --> cancelled: requester cancels
    approved --> [*]
    declined --> [*]
    expired --> [*]
    cancelled --> [*]
```

### 8.5 Day close (spec 0012)

```mermaid
stateDiagram-v2
    [*] --> counted: first count
    counted --> counted: recount
    counted --> locked: lock, report number issued
    locked --> [*]
```

### 8.6 Import (spec 0008)

```mermaid
stateDiagram-v2
    [*] --> validating
    validating --> ready
    validating --> has_errors
    validating --> failed
    has_errors --> validating: corrected file
    ready --> committing
    committing --> committed
    committing --> failed
    ready --> cancelled
    has_errors --> cancelled
    ready --> expired
    has_errors --> expired
    committed --> [*]
```

### 8.7 Savings account (spec 0001)

```mermaid
stateDiagram-v2
    [*] --> active: opened
    active --> frozen: freeze with reason
    frozen --> active: unfreeze
    active --> closed: close at balance 0
    frozen --> closed: close at balance 0
    closed --> [*]
```

## 9. Conceptual data model

Entities across modules and how they relate. Lines that cross a module boundary are IDs only: no foreign keys and no
joins across schemas. Column-level tables per module are in [data-model.md](data-model.md).

```mermaid
erDiagram
    FOUNDATION ||--|{ UNIT : runs
    UNIT ||--|{ SCHOOL_YEAR : has
    SCHOOL_YEAR ||--|{ SEMESTER : splits
    UNIT ||--|{ CLASS_GROUP : has
    CLASS_GROUP ||--o{ HOMEROOM_ASSIGNMENT : "led by"
    STAFF ||--o{ HOMEROOM_ASSIGNMENT : holds
    STUDENT ||--o{ ENROLMENT : "enrolled via"
    CLASS_GROUP ||--o{ ENROLMENT : contains
    GUARDIAN }o--o{ STUDENT : "guardian of"
    ACCOUNT ||--o{ MEMBERSHIP : has
    UNIT ||--o{ MEMBERSHIP : grants
    MEMBERSHIP }o--|| ROLE : "acts as"
    FOUNDATION ||--o{ AGREEMENT : signs
    AGREEMENT ||--o{ ACTIVATION : "activates modules"
    UNIT ||--o{ ACTIVATION : "for"
    STUDENT ||--o| SAVINGS_ACCOUNT : owns
    SAVINGS_ACCOUNT ||--|| LEDGER_ACCOUNT : "backed by"
    DEPOSIT ||--|{ DEPOSIT_LINE : has
    DEPOSIT_LINE }o--|| SAVINGS_ACCOUNT : credits
    CUSTODY_ACCOUNT ||--|| LEDGER_ACCOUNT : "backed by"
    HANDOVER }o--|| CUSTODY_ACCOUNT : empties
    DEBIT_REQUEST }o--|| SAVINGS_ACCOUNT : debits
    DEBIT_REQUEST }o--|| DEDUCTION_PURPOSE : "for"
    DAY_CLOSE ||--|{ DAY_CLOSE_COUNT : has
    LEDGER_JOURNAL ||--|{ LEDGER_POSTING : "sums to zero"
    LEDGER_POSTING }o--|| LEDGER_ACCOUNT : moves
    DEPOSIT ||--|| LEDGER_JOURNAL : posts
    HANDOVER |o--o| LEDGER_JOURNAL : posts
    DEBIT_REQUEST |o--o| LEDGER_JOURNAL : posts
    AUDIT_ENTRY }o--|| ACCOUNT : "done by"
```

Module ownership: `org` (foundation, unit), `roster` (school year, semester, class group, homeroom, enrolment),
`people` (student, guardian, staff), `auth` (account), `access` (membership, role), `entitlement` (agreement,
activation), `finance` (savings, custody, handover, debit, day close), `engines/ledger` (accounts, journals,
postings, in finance's schema), `audit` (entries).

## 10. Deployment

This diagram shows the target infrastructure. The [CI workflow](../../.github/workflows/ci.yml) checks changes. Deployment automation remains separate work.

```mermaid
flowchart TB
    subgraph Users
        U1[Staff and board browsers]
        U2[Console staff browsers]
    end
    subgraph CF[Cloudflare]
        P1[cendekia.app: web app, static assets]
        P2[console.cendekia.app: console, behind Access]
        API[api.cendekia.app: api, Cloud Run domain mapping]
        WAF[WAF, Turnstile, DNS]
    end
    subgraph PROD[GCP project cendekia-prod, asia-southeast1]
        RUN1[Cloud Run service api<br/>min 0, request billing]
        RUN2[Cloud Run worker]
        RJ[Cloud Run Jobs: migrate, backup, reconcile, restore-drill]
        CT[Cloud Tasks queue]
        CSCH[Cloud Scheduler: 3 jobs]
        SM[Secret Manager]
    end
    subgraph DEV[GCP project cendekia-dev]
        STG[staging api, worker, jobs]
    end
    NEONP[(Neon prod: pooled endpoint, PITR)]
    NEOND[(Neon dev and staging branches)]
    R2P[(R2 prod bucket: uploads, exports, backups with object lock)]
    CLK[Clerk prod instance]
    GRA[Grafana Cloud]
    GH[GitHub Actions: build, test, deploy on manual approval]

    U1 --> WAF --> P1
    U2 --> WAF --> P2
    U1 & U2 --> WAF --> API --> RUN1
    RUN1 --> NEONP
    RUN2 --> NEONP
    RJ --> NEONP
    RJ --> R2P
    RUN1 --> R2P
    RUN1 --> CLK
    RUN1 --> CT --> RUN1
    CSCH --> RJ
    SM -.-> RUN1 & RUN2 & RJ
    RUN1 & RUN2 & RJ -.-> GRA
    STG --> NEOND
    GH -->|image + tofu plan| PROD
    GH --> DEV
```

The web app is served at the apex `cendekia.app` (signed-in users work there; there is no `app.` subdomain). Browsers
call the API at `api.cendekia.app` from `https://cendekia.app` and `https://console.cendekia.app`, the origins the api
allows through `CORS_ORIGINS`.

Follow the [release PR sequence](../../CONTRIBUTING.md#releases) for branch promotion.
[Spec 0002](../specs/0002-core-platform-for-the-pilot.md#requirements) calls for eligible merges to `main` to deploy to development.
A valid release tag on `main` targets staging. Only a stable tag with passing staging smoke tests and approval can promote the same digest to production.

## 11. Quality attributes and how the design meets them

| Attribute            | Target (Pilot)                                                                                                              | How                                                                                                                                         |
| -------------------- | --------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| Tenant isolation     | No read or write across units                                                                                               | RLS `ENABLE` + `FORCE` on every tenant table, unit set per transaction, isolation test per table, 404 for another unit's record             |
| Money correctness    | Every rupiah traceable; no edits                                                                                            | Append-only double-entry ledger, journals sum to zero, corrections as reversing entries, nightly reconciliation job                         |
| Exactly-once effects | No double deposit on retry                                                                                                  | Idempotency-Key with stored response; outbox in the same transaction; `event.Once` in consumers                                             |
| Availability         | 99.00% per calendar month in production (0002 NFR-001)                                                                      | Stateless Cloud Run, health check that never touches the database                                                                           |
| Recovery             | At most 24 h lost from a full backup, 6 h within the Neon restore window; RTO set from the drills (0002 NFR-002 to NFR-004) | Neon point-in-time restore, daily backup job to R2, monthly restore drill                                                                   |
| Privacy              | UU 27/2022 PDP                                                                                                              | Least data, NIK and phone stored as digest plus encrypted value, consent records, audit of reads of personal data, no personal data in logs |
| Cost                 | Inside free and credit tiers in year one                                                                                    | Scale to zero, no polling from the API, three scheduled jobs                                                                                |
| Evolvability         | Each module sellable alone                                                                                                  | Module per sellable unit (ADR 0019), boot test per module, contracts and events as the only seams                                           |
