# 0073. School gate arrivals

Status: Adopted for build under Fariz's delegation, 2026-12-26; awaiting his review
Owner: Fariz
Lane: 3
Release: v1.0.0
Epics: EP-62
Modules: attendance, people, access, adapters/fingerspot, apps/frontend/web
Depends on: 0005, 0009, 0022, 0026, 0036, 0037, 0050
Updated: 2026-12-26

## Objective

A duty teacher can move a queue past one supervised reader. A homeroom teacher can check and submit a class without copying a machine report. A guardian can check the gate time before the teacher takes attendance, when the school permits it.

## Evidence and assumptions

Read on 2026-12-26. Product documents describe behaviour across school years. Dates below are publication dates where available.

- [SMK Daka rules](https://smkdaka.sch.id/webutama/wp-content/uploads/2025/11/PEDOMAN-TATA-TERTIB-PESERTA-DIDIK-SMK-DAKA-2024-2025-1.pdf#page=9) for 2024/25 require a pass from the duty teacher for late entry. Leaving early needs separate permission and planned leave needs a written request. A tap cannot issue a pass or permit departure.
- [MI Pembangunan handbook](https://mi.pembangunan.sch.id/assets/media/fileUnit/MI/MI%20-%20Buku%20Panduan%202024-2025.pdf#page=22) for 2024/25 has its own school rules. Neither handbook establishes a national cut-off.
- [Synergetic](https://synergetic.help.tes.com/support/solutions/articles/75000149286) (19 April, year unstated) uses a supervised reception desk with a card fallback. Keep the fallback with the duty teacher to avoid a searchable directory. [Skyward](https://www.skyward.com/blogs/skyward-insider/2019/april/setting-up-a-tardy-kiosk) (April 2019) separates kiosk access from the staff account and uses bell times. [SchoolPass](https://schoolpass.com/solutions/attendance-automation/) (undated) takes physical and digital IDs and lets staff reconcile arrivals.
- [Fingerspot examples](https://developer.fingerspot.io/docs/en/getting-started/) and [callback](https://developer.fingerspot.io/docs/en/api/realtime-attlog-webhook/) (undated) use a machine user PIN, minute precision and no transaction ID for spontaneous scans. Neither page documents a signature or time zone. Require a machine configured with the school's zone and the ten-digit chip string as PIN, including leading zeroes. Do not infer a match from a pupil number. Compatibility with actual hardware remains unverified.
- The lane brief describes 400 pupils in 20 minutes, or one every three seconds on average. The duty teacher currently has to reconcile a paper tick or a machine list. Reuse the 0026 card and 0022 preview. Keep departures in the existing supervised handover journey. Neither the ledger nor the form engine owns these facts.

## Non-Goals

No staff time clock, manual pupil ID, payment, biometric capture, WhatsApp, early release, automated sanction, or automatic attendance submission. No live provider or claim of regulatory approval.

## Requirements

- FR-001. When an operator or principal opens the gate desk, show devices, pairing state, last contact and policy. Allow a new kiosk with a ten-minute single-use code or a machine with a dedicated callback secret and cloud ID. Revocation ends access at once.
- FR-002. When staff scan a ten-digit chip for an active pupil card, bind it once in that unit. The chip follows that exact card's block and retirement. A replacement requires a fresh binding. No other desk resolves chips.
- FR-003. When a paired kiosk submits the card's QR code or a chip, verify the unit, card, active pupil and dated placement. Return only first name, class and local time for a valid arrival. Unknown, blocked and unplaced all give the same neutral response.
- FR-004. When a scan waits offline, send its stable request key and age in whole seconds. Use server receipt minus age. Refuse negative ages or over 24 hours (design bound for a missed school day). Keep a failed network submission for retry. Never transfer a queue across pairings.
- FR-005. Not built yet: the machine can only carry its secret in the callback address, which the API rules refuse until Fariz decides. When an attlog matches the device and is a card entry (verify 3, status 0), reuse the arrival flow. Ignore all other methods, exits, mismatches, malformed and future scans. Reply identically for accepted and ignored callbacks.
- FR-006. When a class is opened, count distinct arrivals and suggest present or late from the earliest arrival per pupil, ahead of a conflicting leave suggestion. Keep the leave visible. A teacher's edit and every submitted register take priority. Missing taps imply nothing.
- FR-007. When the school opts in, return the latest arrival day and its first time through the child's audited portal read, separately from accepted marks.

## Business Rules

- BR-001. Only the digest of a pairing or bearer secret persists on the server. Authenticate before deriving a tenant. Recheck device state at the write. Disable the entire flow unless attendance.devices and the daily register are enabled. Lapsed attendance permits staff reads only.
- BR-002. The school sets a local HH:mm cut-off. Until then all arrivals suggest present. The cut-off minute itself is on time. Use the unit's IANA zone. Store the dated class and the original late decision with each arrival.
- BR-003. A request key belongs to one device and card. Retries can have a larger age. On conflict preserve the first timestamp. A second physical scan cannot add a pupil to a class total twice.

## Quality requirements

- NFR-001. Target one second to clear the pupil feedback on a supervised kiosk. Never cache pupil names or class lists there. Target throughput requires a hardware trial.
- NFR-002. Record staff writes and accepted scans atomically. Keep codes, PINs, payloads, names and bearer secrets out of logs, exports of credentials and audit details.

## User experience

- UX-001. An operator sits at the card desk before term. Pick the class, see the next pupil and tap a card. Advance after a saved link. Keep the current pupil on conflict. At the gate desk the first question is which reader is active. Pair or revoke there, with one-time instructions.
- UX-002. A pupil standing at /kiosk sees a single scan target, a camera option, feedback and “Kartu saya tidak terbaca”. That action directs them to the duty teacher. A network failure shows a pending count. A revoked kiosk needs pairing again.
- UX-003. On a phone at roll call the teacher sees the arrival count, individual time and proposed mark. Review then submit as usual. Guardians see the date and time of arrival on the attendance page, even before submission.

## Contract

Paths under /api/v1/attendance. Staff routes use X-Unit-ID. Exceptions have no session and derive the unit exclusively from the digest. Responses are private and no-store.

| Operation                                           | Method and path                 | Permission                   | Idempotency   | Success                   | Errors          | Covers         |
| --------------------------------------------------- | ------------------------------- | ---------------------------- | ------------- | ------------------------- | --------------- | -------------- |
| getSchoolGate                                       | GET /gate                       | attendance.device.read       | safe          | 200 devices and policy    | gate-off        | FR-001         |
| createGateDevice                                    | POST /devices                   | attendance.device.manage     | key           | 201 device                | gate-conflict   | FR-001         |
| revokeGateDevice                                    | POST /devices/{deviceId}/revoke | attendance.device.manage     | version       | 200 device                | gate-missing    | FR-001         |
| updateGatePolicy                                    | PATCH /gate                     | attendance.device.manage     | version       | 200 policy                | gate-conflict   | FR-006, FR-007 |
| linkGateChip                                        | POST /chips                     | attendance.device.manage     | key           | 200 confirmation          | gate-conflict   | FR-002         |
| pairGateKiosk                                       | POST /kiosk/pair                | attendance.device.connect    | single use    | 200 paired                | gate-denied     | FR-001         |
| recordGateTap                                       | POST /kiosk/taps                | attendance.device.connect    | key           | 200 feedback              | gate-denied     | FR-003, FR-004 |
| receiveGateScan                                     | POST /machine                   | attendance.device.connect    | scan identity | 200 empty                 | none in handler | FR-005         |
| listAttendanceClasses, getAttendanceRegisterPreview | existing                        | attendance.register.read     | safe          | optional count or arrival | existing        | FR-006         |
| getChildAttendance                                  | existing                        | attendance.guardian_day.read | safe          | optional arrival          | existing        | FR-007         |

Device creation takes a label (1–60 printable characters), kind kiosk or machine, cloud ID (machine only, up to 64), and a browser-generated random code (kiosk) or secret (machine). Responses omit secrets. Pairing replaces the code digest with the digest of a fresh browser token. Pairing sends the code and a tap sends the token in the `X-Gate-Credential` header. A tap has a code (26 base32 characters or ten digits) and ageSeconds (0–86400). Chip links carry cardId and ten digits. Policy has lateAfter (empty or HH:mm), shareWithFamily (default false) and version (0 before the first save). Device revocation and policy changes take If-Match. The callback uses a query secret because the server logs paths. Production ingress must redact queries. Events published or consumed here are none.

| Error         | Status | Title                                 | Cause                                        |
| ------------- | ------ | ------------------------------------- | -------------------------------------------- |
| gate-off      | 403    | Gerbang belum dibuka                  | Feature disabled                             |
| gate-missing  | 404    | Perangkat tidak ditemukan             | Unknown device or wrong unit                 |
| gate-conflict | 409    | Periksa kartu atau pengaturan gerbang | Invalid or duplicate link or settings        |
| gate-denied   | 401    | Hubungkan kembali perangkat           | Expired, disabled, revoked or invalid reader |

## Data and threat model

People owns the unit-scoped chip binding to one student card. Attendance owns device, policy and tap history under forced RLS. A NOLOGIN role sees only the device matching a digest. The server checks entitlement again on public writes. A child-scoped security definer returns only the scoped child's latest arrival under opt-in. No family table grants. Use people cards, roster ClassGroupOf and ClassName, org Unit, entitlement Check and audit Record. A copied card or compromised reader can suggest a false arrival. A teacher reviews it. A leaked machine URL needs immediate revocation. No machine access to feedback or directory. Restrict kiosk storage to a supervised browser profile, clear successful queue entries, and never sign staff into that profile. Fariz must review retention and privacy before rollout.

## Acceptance Criteria

- AC-001 C1/C5. Given an enabled operator, when a kiosk pairs within ten minutes, only it can tap until revoked. Expired and concurrent second claims fail. Covers FR-001, BR-001, UX-001.
- AC-002 C2/C4. Given a class, when staff bind chips, another unit, a duplicate, a blocked card or a non-student cannot create a usable link. Covers FR-002, FR-003, UX-001.
- AC-003 C3/C6. Given a delayed scan, when two copies arrive with different ages, count it once. A different card with that key fails. Earlier distinct arrivals win in the school's zone. Covers FR-004, BR-002, BR-003.
- AC-004 C7. Given a configured machine, when card in, card out, biometric, malformed or wrong-secret requests arrive, only card in counts and replies match. Covers FR-005, NFR-002.
- AC-005 C1/C4. Given two classes, when a homeroom teacher reviews their own, the other's arrivals stay hidden. Correcting a suggestion wins and later taps leave the revision intact. Covers FR-006, UX-003.
- AC-006 C4/C5. Given two children, when sharing is enabled, only the authorised guardian can read their child's arrival. Direct family table access fails. Off or lapsed devices cannot write. Covers FR-007, BR-001, NFR-002.
- AC-007 C12. Given a supervised phone or desktop, when a pupil taps or asks for help, show brief feedback, recover focus and resume after a network failure. Covers UX-002, NFR-001.

## Stories

ST-62.0 contract and generated client, ST-62.1 device and chip capture, ST-62.2 gate desk, kiosk, register and portal, ST-62.3 live proof.
