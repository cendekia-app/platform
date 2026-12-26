# Send a breach notice

- Purpose: give the foundation written notice of a suspected personal data breach within 24 hours, and help it meet its own 72-hour duty
- When to use: an incident is marked a suspected breach in [Respond to an incident](respond-to-an-incident.md)
- Environments: production (rehearse in staging with synthetic recipients)
- Owner: the incident lead
- Last tested: not yet

**Status: draft.** The owner has not approved the template wording, and it has had no legal review. Get both before the
first school goes live. In a real incident before then, the owner approves the text before it is sent.

## Two clocks

| Clock      | Starts when                                          | Due              | Who sends      | To whom                                                                                  |
| ---------- | ---------------------------------------------------- | ---------------- | -------------- | ---------------------------------------------------------------------------------------- |
| Processor  | Cendekia becomes aware of a suspected breach         | 24 elapsed hours | Cendekia       | The foundation's contact and board members                                               |
| Controller | The foundation becomes aware of a protection failure | 72 elapsed hours | The foundation | Affected people (for a child, the verified representative) and the statutory institution |

The clocks run separately, count nights and holidays, and never restart. Correcting or reclassifying the incident does
not move them.

## Before you start

- The awareness time from the incident record.
- The foundation's verified contacts from the restricted record. Do not take an address from the message that reported
  the breach.
- What is known now. Missing facts do not delay the notice: write "belum diketahui" and follow up.

## Steps

1. Fill in the template below. Use categories and counts, no names, NISN, NIK, phone numbers or emails.

   Check: another person reads it and finds no personal data and no guess stated as fact.

2. Verify each recipient: the address matches the verified list, and the person still holds the role. If a contact may
   be involved in the breach, leave them out and use another board member.

3. Get the owner's approval of the text. If the owner cannot be reached by hour 20, their named backup approves.

4. Send it in writing. The `incident_notice` message template exists, but the console action that sends it is not built
   yet, so send from the official Cendekia address until it ships. Send to each recipient separately.

   Check: for each recipient, record channel, time sent and proof of delivery. "Sent" without proof is not delivered.
   One missing recipient leaves the notice incomplete.

5. Phone the foundation's contact to confirm they have read it. Record the time they confirm: it may start their clock.
   Do not advise them on whether it does; that is for the foundation and its adviser.

6. Give the foundation what it needs for its own notices: the facts, the affected categories and counts, and a list of
   affected people through a protected channel, never as an email attachment.

7. The foundation decides whether a public notice is needed. Ask for the decision in writing and record it, along with
   who decided. If it says yes, the public notice joins the required set.

8. Send an update when a material fact changes, and at least every 24 hours until the incident is contained.

## Template: Cendekia to the foundation

```text
Perihal: Pemberitahuan insiden data – [nama yayasan]

Kepada pengurus [nama yayasan],

Pada [tanggal, jam WIB] kami mengetahui adanya dugaan insiden yang menyangkut data pribadi di [nama unit].

Apa yang terjadi
[Dua atau tiga kalimat. Kapan dan bagaimana data terbuka. Tulis "belum diketahui" jika memang belum.]

Data yang terdampak
Jenis data: [misalnya nama siswa, kelas, saldo tabungan]
Perkiraan jumlah orang: [jumlah atau "belum diketahui"]

Yang sudah kami lakukan
[Tindakan penghentian dan waktunya.]

Yang sedang kami lakukan
[Pemeriksaan dan pemulihan, dengan perkiraan waktu.]

Yang perlu dilakukan yayasan
1. Tunjuk satu orang yang dapat kami hubungi kapan saja selama insiden ini.
2. Catat waktu yayasan menerima pemberitahuan ini.
3. Periksa kewajiban yayasan untuk memberi tahu orang yang terdampak dan lembaga yang berwenang. Kami siap
   menyediakan data yang dibutuhkan.

Kabar berikutnya kami kirim paling lambat [tanggal, jam WIB].

Kontak: [nama dan nomor petugas Cendekia]
Nomor insiden: [nomor]
```

## Template: the foundation to affected people

Offered to the foundation as a starting point. The foundation decides the wording and sends it.

```text
Kepada Bapak/Ibu orang tua/wali siswa [nama unit],

Pada [tanggal] terjadi insiden yang [membuat / mungkin membuat] sebagian data siswa terbuka kepada pihak yang tidak berhak. [Bila belum pasti: Kami masih memeriksanya dan akan mengabari lagi paling lambat tanggal, jam WIB.]

Data yang terdampak: [jenis data]
Kapan dan bagaimana: [penjelasan singkat]
Yang sudah dilakukan: [penghentian dan pemulihan]
Yang dapat Bapak/Ibu lakukan: [misalnya abaikan pesan yang meminta PIN atau transfer atas nama sekolah]

Sekolah tidak pernah meminta PIN melalui telepon atau pesan.

Pertanyaan: [nama, nomor dan jam layanan di sekolah]
[Nama yayasan], [tanggal]
```

## Verify

- Every required recipient has a channel, a time and proof of delivery, before hour 24 from Cendekia's awareness.
- The foundation's own notices, and its public-notice decision, are recorded or still tracked with their due time.

## Roll back

A sent notice cannot be recalled. If it was wrong, send a correction that names what changed; keep both versions.

## Escalation

- Hour 20 without complete delivery: call the owner. After hour 24, send it anyway and record why it was late.
- Hour 68 on the foundation's clock: call the foundation's contact and tell the owner.
- Questions about the law go to the foundation's adviser and Cendekia's own; do not answer them from this page.

## References

[Notice duties](../specs/0009-audit-and-privacy.md) (FR-027 to FR-029, BR-004, BR-007) ·
[Pilot service levels](../specs/0002-core-platform-for-the-pilot.md) (FR-030, NFR-005)
