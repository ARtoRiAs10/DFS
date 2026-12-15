# Security & OWASP checklist

Report via GitHub Security Advisories. **Demo/trust-boundary note:** plaintext gRPC without auth — for learning/local clusters only; add TLS + auth before any shared deployment.

| OWASP 2021 | Control / gap |
|---|---|
| A01 Broken access control | No authN/Z in this practice stack (gap, documented). Any client that can reach the master port can read/write all files — bind to trusted networks only. |
| A02 Crypto/in-transit | `insecure.NewCredentials()` (plaintext). Production: TLS credentials + token auth on both hops. |
| A03 Injection | No shell/SQL; filename is metadata only (never used as a filesystem path in this in-memory impl — if you add disk storage, path-traversal-validate filenames!). |
| A04 Insecure design / DoS | Whole-file messages with no size cap → add `MaxRecvMsgSize` limits + reject empty filenames (done) before exposing. |
| A05 Misconfiguration | Addresses via env (`WORKER_ADDR`/`MASTER_ADDR`); containers run as non-root `app`; compose keeps worker off host ports optionally (edit ports in real deployments). |
| A06 Components | go.mod pinned (grpc 1.65, protobuf 1.34) + Dependabot gomod weekly. |
| Data integrity | Worker returns the file's stored filename (not caller-supplied on download); defensive byte copies prevent aliasing corruption. |
