# Purge expired uploads

The API and nightly reconcile job use the files bucket. Configure `R2_ACCOUNT_ID`, `R2_FILES_BUCKET`,
`R2_ACCESS_KEY_ID` and `R2_SECRET_ACCESS_KEY` together. Supply credentials through the secret manager.
Use bucket-scoped S3 credentials for each workload. Keep the backup bucket separate. Allow browser PUT requests
from the web origin with the signed content type. Never log signed URLs.

Apply document migration 0003 before running the job. Schedule `job reconcile` daily at 02:00 Asia/Jakarta with
the reconcile database login. Missing R2 configuration disables upload operations and produces a purge warning.
Partial configuration fails startup of the API and reports a job error.

The job deletes pending objects 24 hours after their upload URLs expire. It locks each row and marks it expired
only after storage confirms deletion. A failed deletion leaves the row pending and does not block later objects.
After fixing connectivity or permissions, rerun reconcile. Repeating an S3 delete is safe. Claimed files and
previous logos remain available. Purged temporary files cannot be restored. Request a new upload if needed.

Before enabling in staging, verify a synthetic PUT with the returned headers, claim it, and confirm a later purge
leaves the permanent object intact. Check that an unclaimed fixture past the grace period disappears.
