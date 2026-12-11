# FINDINGS

Active, actionable bugs, security issues, and correctness problems.
Completed work and deprecation decisions are omitted. Modernization plans
live in [`ROADMAP.md`](ROADMAP.md).

Use the **ID** when commenting or assigning work. Update **Status** in the
same change as the code or decision, and remove the item when it is complete.

## Status

| Status | Meaning |
| --- | --- |
| Open | Not started |
| In Progress | Being fixed |
| Needs Approval | Behavior or compatibility change that needs a decision |

Severity: **security** > **bug** > **race** > **correctness** > **docs**.

## Index

There are no open findings. The ones that were fixed in v1.1 are described in
[`Documentation/RELEASE_NOTES_1.1.md`](Documentation/RELEASE_NOTES_1.1.md).

## Accepted until the next major version

Fixed in v1.1 only as an option, as a new default would break callers:

| ID | Package | Remaining risk | Option |
| --- | --- | --- | --- |
| F-CFG-02 | configloader | `file://` reads any path, up to 16 MB | `Factory.WithFileReader`, `FilesIn` |
| F-CFG-04 | configloader | The first `Load` sets `CONFIG_DIR` in the process environment | - |
| F-URL-01 | urlutil | `GetPublicEndpointURL` trusts `X-Forwarded-Proto` and `Host` | `PublicEndpoint` |
| F-X-02 | repo | Process-global mutable hooks | `Expander`, `print.Registry`, `flake.NewIDGenerator` |
