# Receipt inventory ordering
Deduplicate artifact IDs and retain the earliest captures within the inspected inventory if the 200-download limit is reached. This avoids intentionally preferentially retaining late polls. Inventory paging and expiration can still omit earlier captures; no complete-history claim. Newest receipts may be skipped on a saturated day. No model changes.
