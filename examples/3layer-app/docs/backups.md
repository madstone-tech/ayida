# Backup storage

Backup storage is an object storage bucket that keeps the daily backups of the Primary DB. It exists so that operators can restore the data after a failure, an operator error or data corruption.

Once each day, the Primary DB writes a full backup to the bucket. Only the Primary DB writes to Backup storage. The Backend API and the Read replica do not use it.

A daily backup can lose up to one day of writes. The Read replica keeps a more recent copy, but it also copies errors, for example deleted rows. Thus the backups are the last line of recovery.

Operators must test a restore from the bucket at regular intervals. They must also keep the bucket private, because the backups contain email addresses and password hashes.
