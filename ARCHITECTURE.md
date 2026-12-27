# Architecture 1 · synthetic VND wallets

A Go API owns a PostgreSQL ledger. Separate adapters translate HTTP and SQL.
The database holds the only authoritative state. All amounts are signed
64-bit integers. The opening equity leg uses a null wallet. A deferred
constraint checks leg direction, amount and balance at commit. Correction
adds an inverse pair linked to one original. Only the source owner can read
a transfer. Reversing requires control of both accounts in this lab.

1. Authenticate the client by server-side digest. Reject invalid schema,
   duplicate fields, unknown names, non-integers and malformed keys.
2. Lock the client/operation/key digest and both wallets in UUID order.
   Recheck current ownership and client access before replay. Compare the
   canonical payload fingerprint. Retain final results indefinitely.
3. Apply a per-client fixed UTC minute budget to new authorized operations.
   Replays bypass it. Admission checks precede business rules. Missing policy
   fails closed. Frozen, limit, funds and overflow denials are durable.
4. Commit balances, entries, result, audit and per-target outbox together.
   Errors roll back. A lost response requires the same key. If PostgreSQL is
   down, a database audit cannot be guaranteed. Count failures separately.
5. Delivery runs outside the transaction. Never feed an audit back into the
   write path. Keep monitoring endpoints off the client listener.

The demo runs on loopback with per-run credentials and a disposable private
cluster. This is a single-node exercise with no production availability claim.
